package scheduler

import (
	"context"
	"log"
	"math/rand"
	"sync"

	"github.com/robfig/cron/v3"
	gh "github.com/timoelsesser/go-repo-finder/internal/github"
	"github.com/timoelsesser/go-repo-finder/internal/storage"
	"github.com/timoelsesser/go-repo-finder/internal/telegram"
)

type Scheduler struct {
	cron       *cron.Cron
	github     *gh.Client
	telegram   *telegram.Bot
	storage    *storage.Storage
	chatID     int64
	jobID      cron.EntryID
	mu         sync.Mutex
}

func New(github *gh.Client, tg *telegram.Bot, store *storage.Storage, chatID int64) *Scheduler {
	c := cron.New(cron.WithChain(
		cron.Recover(cron.DefaultLogger),
	))

	return &Scheduler{
		cron:     c,
		github:   github,
		telegram: tg,
		storage:  store,
		chatID:   chatID,
	}
}

func (s *Scheduler) AddJob(schedule string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	id, err := s.cron.AddFunc(schedule, func() {
		s.sendRepos()
	})
	if err != nil {
		return err
	}
	s.jobID = id
	return nil
}

// UpdateSchedule updates the cron schedule
func (s *Scheduler) UpdateSchedule(schedule string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Remove old job
	if s.jobID != 0 {
		s.cron.Remove(s.jobID)
	}

	id, err := s.cron.AddFunc(schedule, func() {
		s.sendRepos()
	})
	if err != nil {
		return err
	}
	s.jobID = id
	log.Printf("Schedule updated: %s", schedule)
	return nil
}

func (s *Scheduler) Start() {
	s.cron.Start()
}

func (s *Scheduler) Stop() context.Context {
	return s.cron.Stop()
}

func (s *Scheduler) RunNow() {
	s.sendRepos()
}

func (s *Scheduler) sendRepos() {
	ctx := context.Background()

	// Get user settings
	settings, err := s.storage.GetUserSettings(s.chatID)
	if err != nil {
		log.Printf("Error getting user settings: %v", err)
		settings = storage.DefaultSettings(s.chatID)
	}

	// Check if auto-send is enabled
	if !settings.AutoSendOn {
		log.Println("Auto-send is disabled, skipping")
		return
	}

	// Use settings for search
	params := gh.SearchParams{
		Keywords:  settings.Keywords,
		Topics:    settings.Topics,
		MinStars:  settings.MinStars,
		MaxStars:  settings.MaxStars,
		Language:  "go",
		Limit:     50, // Get more to filter
		SortBy:    "updated",
		TimeFrame: "6months",
	}

	repos, err := s.github.SearchWithParams(ctx, params)
	if err != nil {
		// Fallback to default search
		repos, err = s.github.SearchGoAIRepos(ctx)
		if err != nil {
			log.Printf("Error fetching repos: %v", err)
			return
		}
	}

	if len(repos) == 0 {
		log.Println("No repos found")
		return
	}

	// Filter out already sent repos
	var newRepos []gh.Repo
	for _, repo := range repos {
		sent, err := s.storage.IsSent(repo.URL)
		if err != nil {
			log.Printf("Error checking if repo is sent: %v", err)
			continue
		}
		if !sent {
			newRepos = append(newRepos, repo)
		}
	}

	if len(newRepos) == 0 {
		log.Println("No new repos to send")
		return
	}

	// Shuffle and pick repos based on settings
	rand.Shuffle(len(newRepos), func(i, j int) {
		newRepos[i], newRepos[j] = newRepos[j], newRepos[i]
	})

	count := min(settings.ReposPerSend, len(newRepos))
	for i := 0; i < count; i++ {
		repo := newRepos[i]

		if err := s.telegram.SendRepo(ctx, repo); err != nil {
			log.Printf("Error sending repo %s: %v", repo.FullName, err)
			continue
		}

		if err := s.storage.MarkSent(repo.URL, repo.FullName); err != nil {
			log.Printf("Error marking repo as sent: %v", err)
		}

		log.Printf("Sent repo: %s", repo.FullName)
	}
}

package github

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/go-github/v80/github"
)

type Client struct {
	gh *github.Client
}

type Repo struct {
	Name        string
	FullName    string
	URL         string
	Description string
	Stars       int
	Forks       int
	Topics      []string
	CreatedAt   time.Time
	PushedAt    time.Time
	Language    string
}

// SearchParams for custom searches
type SearchParams struct {
	Keywords  []string
	Topics    []string
	MinStars  int
	MaxStars  int
	Language  string
	Limit     int
	SortBy    string // stars, updated, created
	TimeFrame string // recent, week, month, 3months, 6months, year
}

func New(token string) *Client {
	var gh *github.Client
	if token != "" {
		gh = github.NewClient(nil).WithAuthToken(token)
	} else {
		gh = github.NewClient(nil)
	}
	return &Client{gh: gh}
}

// SearchWithParams searches repos with custom parameters
func (c *Client) SearchWithParams(ctx context.Context, params SearchParams) ([]Repo, error) {
	now := time.Now()
	
	// Calculate time frame
	var createdAfter string
	switch params.TimeFrame {
	case "recent", "week":
		createdAfter = now.AddDate(0, 0, -14).Format("2006-01-02")
	case "month":
		createdAfter = now.AddDate(0, -1, 0).Format("2006-01-02")
	case "3months":
		createdAfter = now.AddDate(0, -3, 0).Format("2006-01-02")
	case "year":
		createdAfter = now.AddDate(-1, 0, 0).Format("2006-01-02")
	default: // 6months
		createdAfter = now.AddDate(0, -6, 0).Format("2006-01-02")
	}

	var allRepos []Repo
	seen := make(map[string]bool)

	// Search by topics
	topics := params.Topics
	if len(topics) == 0 && len(params.Keywords) > 0 {
		topics = params.Keywords
	}

	for _, topic := range topics {
		query := fmt.Sprintf(
			"language:%s created:>%s stars:%d..%d topic:%s",
			params.Language, createdAfter, params.MinStars, params.MaxStars, topic,
		)

		opts := &github.SearchOptions{
			Sort:  params.SortBy,
			Order: "desc",
			ListOptions: github.ListOptions{
				PerPage: params.Limit * 2, // Get more to filter
			},
		}

		result, _, err := c.gh.Search.Repositories(ctx, query, opts)
		if err != nil {
			continue
		}

		for _, r := range result.Repositories {
			url := r.GetHTMLURL()
			if seen[url] {
				continue
			}
			seen[url] = true

			repo := Repo{
				Name:        r.GetName(),
				FullName:    r.GetFullName(),
				URL:         url,
				Description: r.GetDescription(),
				Stars:       r.GetStargazersCount(),
				Forks:       r.GetForksCount(),
				Topics:      r.Topics,
				CreatedAt:   r.GetCreatedAt().Time,
				PushedAt:    r.GetPushedAt().Time,
				Language:    r.GetLanguage(),
			}
			allRepos = append(allRepos, repo)
		}

		time.Sleep(100 * time.Millisecond)
	}

	// Also search by keywords in description/name
	for _, kw := range params.Keywords {
		query := fmt.Sprintf(
			"language:%s created:>%s stars:%d..%d %s in:name,description",
			params.Language, createdAfter, params.MinStars, params.MaxStars, kw,
		)

		opts := &github.SearchOptions{
			Sort:  params.SortBy,
			Order: "desc",
			ListOptions: github.ListOptions{
				PerPage: params.Limit,
			},
		}

		result, _, err := c.gh.Search.Repositories(ctx, query, opts)
		if err != nil {
			continue
		}

		for _, r := range result.Repositories {
			url := r.GetHTMLURL()
			if seen[url] {
				continue
			}
			seen[url] = true

			repo := Repo{
				Name:        r.GetName(),
				FullName:    r.GetFullName(),
				URL:         url,
				Description: r.GetDescription(),
				Stars:       r.GetStargazersCount(),
				Forks:       r.GetForksCount(),
				Topics:      r.Topics,
				CreatedAt:   r.GetCreatedAt().Time,
				PushedAt:    r.GetPushedAt().Time,
				Language:    r.GetLanguage(),
			}
			allRepos = append(allRepos, repo)
		}

		time.Sleep(100 * time.Millisecond)
	}

	// Sort by stars and limit
	if len(allRepos) > params.Limit {
		// Simple sort by stars desc
		for i := 0; i < len(allRepos)-1; i++ {
			for j := i + 1; j < len(allRepos); j++ {
				if allRepos[j].Stars > allRepos[i].Stars {
					allRepos[i], allRepos[j] = allRepos[j], allRepos[i]
				}
			}
		}
		allRepos = allRepos[:params.Limit]
	}

	return allRepos, nil
}

// SearchGoAIRepos searches for Go repositories related to AI
// Criteria:
// - Language: Go
// - Stars: 10-1000 (hidden gems, not too popular)
// - Created: last 6 months
// - Pushed: last 2 weeks (active development)
// - Topics: ai, llm, machine-learning, openai, gpt, langchain, etc.
func (c *Client) SearchGoAIRepos(ctx context.Context) ([]Repo, error) {
	// Calculate date thresholds
	now := time.Now()
	createdAfter := now.AddDate(0, -6, 0).Format("2006-01-02")  // 6 months ago
	pushedAfter := now.AddDate(0, 0, -14).Format("2006-01-02") // 2 weeks ago

	// AI-related topics to search
	aiTopics := []string{
		"ai", "llm", "machine-learning", "openai", "gpt", 
		"langchain", "chatgpt", "artificial-intelligence",
		"generative-ai", "rag", "embeddings", "vector-database",
	}

	var allRepos []Repo
	seen := make(map[string]bool)

	for _, topic := range aiTopics {
		query := fmt.Sprintf(
			"language:go created:>%s pushed:>%s stars:10..1000 topic:%s",
			createdAfter, pushedAfter, topic,
		)

		opts := &github.SearchOptions{
			Sort:  "updated",
			Order: "desc",
			ListOptions: github.ListOptions{
				PerPage: 30,
			},
		}

		result, _, err := c.gh.Search.Repositories(ctx, query, opts)
		if err != nil {
			// Continue with other topics if one fails
			continue
		}

		for _, r := range result.Repositories {
			url := r.GetHTMLURL()
			if seen[url] {
				continue
			}
			seen[url] = true

			repo := Repo{
				Name:        r.GetName(),
				FullName:    r.GetFullName(),
				URL:         url,
				Description: r.GetDescription(),
				Stars:       r.GetStargazersCount(),
				Forks:       r.GetForksCount(),
				Topics:      r.Topics,
				CreatedAt:   r.GetCreatedAt().Time,
				PushedAt:    r.GetPushedAt().Time,
				Language:    r.GetLanguage(),
			}
			allRepos = append(allRepos, repo)
		}

		// Small delay to avoid rate limiting
		time.Sleep(100 * time.Millisecond)
	}

	return allRepos, nil
}

// SearchTrendingGoRepos searches for trending Go repos (broader search)
func (c *Client) SearchTrendingGoRepos(ctx context.Context) ([]Repo, error) {
	now := time.Now()
	createdAfter := now.AddDate(0, -3, 0).Format("2006-01-02") // 3 months ago
	pushedAfter := now.AddDate(0, 0, -7).Format("2006-01-02")  // 1 week ago

	query := fmt.Sprintf(
		"language:go created:>%s pushed:>%s stars:50..2000",
		createdAfter, pushedAfter,
	)

	opts := &github.SearchOptions{
		Sort:  "stars",
		Order: "desc",
		ListOptions: github.ListOptions{
			PerPage: 50,
		},
	}

	result, _, err := c.gh.Search.Repositories(ctx, query, opts)
	if err != nil {
		return nil, err
	}

	var repos []Repo
	for _, r := range result.Repositories {
		repo := Repo{
			Name:        r.GetName(),
			FullName:    r.GetFullName(),
			URL:         r.GetHTMLURL(),
			Description: r.GetDescription(),
			Stars:       r.GetStargazersCount(),
			Forks:       r.GetForksCount(),
			Topics:      r.Topics,
			CreatedAt:   r.GetCreatedAt().Time,
			PushedAt:    r.GetPushedAt().Time,
			Language:    r.GetLanguage(),
		}
		repos = append(repos, repo)
	}

	return repos, nil
}

func (r *Repo) TopicsString() string {
	if len(r.Topics) == 0 {
		return "none"
	}
	if len(r.Topics) > 5 {
		return strings.Join(r.Topics[:5], ", ")
	}
	return strings.Join(r.Topics, ", ")
}

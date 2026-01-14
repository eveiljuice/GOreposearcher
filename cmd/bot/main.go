package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/timoelsesser/go-repo-finder/config"
	"github.com/timoelsesser/go-repo-finder/internal/ai"
	"github.com/timoelsesser/go-repo-finder/internal/github"
	"github.com/timoelsesser/go-repo-finder/internal/scheduler"
	"github.com/timoelsesser/go-repo-finder/internal/storage"
	"github.com/timoelsesser/go-repo-finder/internal/telegram"
)

func main() {
	runNow := flag.Bool("now", false, "Run immediately without waiting for schedule")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if cfg.TelegramBotToken == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN is required")
	}
	if cfg.TelegramChatID == "" {
		log.Fatal("TELEGRAM_CHAT_ID is required")
	}

	// Initialize storage
	store, err := storage.New(cfg.DBPath)
	if err != nil {
		log.Fatalf("Failed to init storage: %v", err)
	}
	defer store.Close()

	// Initialize GitHub client
	gh := github.New(cfg.GitHubToken)

	// Initialize AI client (optional)
	var aiClient *ai.Client
	if cfg.OpenAIAPIKey != "" {
		aiClient = ai.New(cfg.OpenAIAPIKey)
		log.Println("AI search enabled")
	} else {
		log.Println("AI search disabled (no OPENAI_API_KEY)")
	}

	// Initialize Telegram bot with AI and GitHub
	tg, err := telegram.New(cfg.TelegramBotToken, cfg.TelegramChatID, aiClient, gh, store)
	if err != nil {
		log.Fatalf("Failed to init telegram bot: %v", err)
	}

	// Get chat ID as int64 for scheduler
	chatID := int64(0)
	if cfg.TelegramChatID != "" {
		var parseErr error
		chatID, parseErr = parseChatID(cfg.TelegramChatID)
		if parseErr != nil {
			log.Fatalf("Invalid chat ID: %v", parseErr)
		}
	}

	// Initialize scheduler with chat ID
	sched := scheduler.New(gh, tg, store, chatID)

	// Set callback for settings changes
	tg.SetOnSettingsChange(func(chatID int64, settings *storage.UserSettings) {
		if settings.CronSchedule != "" {
			if err := sched.UpdateSchedule(settings.CronSchedule); err != nil {
				log.Printf("Failed to update schedule: %v", err)
			}
		}
	})

	if err := sched.AddJob(cfg.CronSchedule); err != nil {
		log.Fatalf("Failed to add cron job: %v", err)
	}

	log.Printf("Starting Go Repo Finder bot...")
	log.Printf("Schedule: %s", cfg.CronSchedule)

	if *runNow {
		log.Println("Running immediately...")
		sched.RunNow()
	}

	sched.Start()

	// Start bot in background
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	go tg.Start(ctx)

	log.Println("Bot is running. Press Ctrl+C to stop.")

	<-ctx.Done()

	log.Println("Shutting down...")
	<-sched.Stop().Done()
	log.Println("Goodbye!")
}

func parseChatID(s string) (int64, error) {
	var id int64
	_, err := fmt.Sscanf(s, "%d", &id)
	return id, err
}

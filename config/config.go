package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	TelegramBotToken string
	TelegramChatID   string
	GitHubToken      string
	OpenAIAPIKey     string
	CronSchedule     string
	DBPath           string
}

func Load() (*Config, error) {
	_ = godotenv.Load() // ignore error if .env doesn't exist

	cfg := &Config{
		TelegramBotToken: os.Getenv("TELEGRAM_BOT_TOKEN"),
		TelegramChatID:   os.Getenv("TELEGRAM_CHAT_ID"),
		GitHubToken:      os.Getenv("GITHUB_TOKEN"),
		OpenAIAPIKey:     os.Getenv("OPENAI_API_KEY"),
		CronSchedule:     os.Getenv("CRON_SCHEDULE"),
		DBPath:           os.Getenv("DB_PATH"),
	}

	// defaults
	if cfg.CronSchedule == "" {
		cfg.CronSchedule = "0 9,18 * * *" // 9:00 and 18:00 every day
	}
	if cfg.DBPath == "" {
		cfg.DBPath = "repos.db"
	}

	return cfg, nil
}

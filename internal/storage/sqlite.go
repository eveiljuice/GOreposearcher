package storage

import (
	"database/sql"
	"encoding/json"
	"time"

	_ "modernc.org/sqlite"
)

type Storage struct {
	db *sql.DB
}

type SentRepo struct {
	ID       int64
	RepoURL  string
	RepoName string
	SentAt   time.Time
}

// UserSettings stores per-user bot preferences
type UserSettings struct {
	ChatID       int64    `json:"chat_id"`
	AutoSendOn   bool     `json:"auto_send_on"`
	Keywords     []string `json:"keywords"`
	Topics       []string `json:"topics"`
	MinStars     int      `json:"min_stars"`
	MaxStars     int      `json:"max_stars"`
	CronSchedule string   `json:"cron_schedule"`
	ReposPerSend int      `json:"repos_per_send"`
}

// DefaultSettings returns default user settings
func DefaultSettings(chatID int64) *UserSettings {
	return &UserSettings{
		ChatID:       chatID,
		AutoSendOn:   true,
		Keywords:     []string{"ai", "llm", "openai", "gpt"},
		Topics:       []string{"ai", "llm", "machine-learning", "openai", "gpt", "langchain", "chatgpt"},
		MinStars:     10,
		MaxStars:     1000,
		CronSchedule: "0 9,18 * * *",
		ReposPerSend: 3,
	}
}

func New(dbPath string) (*Storage, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	s := &Storage{db: db}
	if err := s.migrate(); err != nil {
		return nil, err
	}

	return s, nil
}

func (s *Storage) migrate() error {
	query := `
	CREATE TABLE IF NOT EXISTS sent_repos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		repo_url TEXT UNIQUE NOT NULL,
		repo_name TEXT NOT NULL,
		sent_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_repo_url ON sent_repos(repo_url);
	
	CREATE TABLE IF NOT EXISTS user_settings (
		chat_id INTEGER PRIMARY KEY,
		settings_json TEXT NOT NULL,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`
	_, err := s.db.Exec(query)
	return err
}

// GetUserSettings retrieves settings for a chat
func (s *Storage) GetUserSettings(chatID int64) (*UserSettings, error) {
	var settingsJSON string
	err := s.db.QueryRow("SELECT settings_json FROM user_settings WHERE chat_id = ?", chatID).Scan(&settingsJSON)
	if err == sql.ErrNoRows {
		return DefaultSettings(chatID), nil
	}
	if err != nil {
		return nil, err
	}

	var settings UserSettings
	if err := json.Unmarshal([]byte(settingsJSON), &settings); err != nil {
		return DefaultSettings(chatID), nil
	}
	settings.ChatID = chatID
	return &settings, nil
}

// SaveUserSettings saves settings for a chat
func (s *Storage) SaveUserSettings(settings *UserSettings) error {
	data, err := json.Marshal(settings)
	if err != nil {
		return err
	}

	_, err = s.db.Exec(`
		INSERT INTO user_settings (chat_id, settings_json, updated_at) 
		VALUES (?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(chat_id) DO UPDATE SET 
			settings_json = excluded.settings_json,
			updated_at = CURRENT_TIMESTAMP
	`, settings.ChatID, string(data))
	return err
}

func (s *Storage) IsSent(repoURL string) (bool, error) {
	var count int
	err := s.db.QueryRow("SELECT COUNT(*) FROM sent_repos WHERE repo_url = ?", repoURL).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *Storage) MarkSent(repoURL, repoName string) error {
	_, err := s.db.Exec(
		"INSERT OR IGNORE INTO sent_repos (repo_url, repo_name) VALUES (?, ?)",
		repoURL, repoName,
	)
	return err
}

func (s *Storage) GetSentCount() (int, error) {
	var count int
	err := s.db.QueryRow("SELECT COUNT(*) FROM sent_repos").Scan(&count)
	return count, err
}

func (s *Storage) Close() error {
	return s.db.Close()
}

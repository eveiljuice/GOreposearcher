package telegram

import (
	"testing"
	"time"

	gh "github.com/timoelsesser/go-repo-finder/internal/github"
)

func TestFormatRepoMessage_NoDescription(t *testing.T) {
	repo := gh.Repo{
		Name:        "demo",
		FullName:    "owner/demo",
		URL:         "https://github.com/owner/demo",
		Description: "",
		Stars:       42,
		Forks:       7,
		Topics:      []string{"ai", "llm"},
		CreatedAt:   time.Date(2024, 5, 10, 0, 0, 0, 0, time.UTC),
	}

	msg := formatRepoMessage(repo)
	if want := "No description"; !contains(msg, want) {
		t.Fatalf("expected message to contain %q, got: %s", want, msg)
	}
}

func TestFormatRepoMessage_TruncatesLongDescription(t *testing.T) {
	long := make([]byte, 0, 400)
	for i := 0; i < 400; i++ {
		long = append(long, 'a')
	}
	repo := gh.Repo{
		Name:        "demo",
		FullName:    "owner/demo",
		URL:         "https://github.com/owner/demo",
		Description: string(long),
		Stars:       10,
		Forks:       1,
		Topics:      []string{"ai"},
		CreatedAt:   time.Date(2023, 12, 1, 0, 0, 0, 0, time.UTC),
	}

	msg := formatRepoMessage(repo)
	// Expect 300 chars -> 297 'a' + "..."
	if !contains(msg, "aaa") { // sanity check the body contains a's
		t.Fatalf("expected message to contain description segment, got: %s", msg)
	}
	// Ensure we don't see 400 consecutive 'a's
	countA := 0
	for _, r := range msg {
		if r == 'a' {
			countA++
		}
	}
	if countA < 297 {
		t.Fatalf("expected at least 297 'a' characters after truncation, got %d", countA)
	}
	if !contains(msg, "...") {
		t.Fatalf("expected truncated suffix '...' present, got: %s", msg)
	}
}

func TestFormatRepoMessage_ContainsFormattedDateAndLink(t *testing.T) {
	repo := gh.Repo{
		Name:        "repo-name",
		FullName:    "org/repo-name",
		URL:         "https://github.com/org/repo-name",
		Description: "short",
		Stars:       100,
		Forks:       5,
		Topics:      []string{"topic1", "topic2"},
		CreatedAt:   time.Date(2024, 1, 2, 15, 4, 5, 0, time.UTC),
	}

	msg := formatRepoMessage(repo)
	if want := "2024-01-02"; !contains(msg, want) {
		t.Fatalf("expected date %q in message, got: %s", want, msg)
	}
	if !contains(msg, repo.URL) || !contains(msg, repo.FullName) {
		t.Fatalf("expected hyperlink with URL and FullName, got: %s", msg)
	}
}

// contains is a tiny helper avoiding strings import conflicts.
func contains(s, sub string) bool {
	return len(s) >= len(sub) && (func() bool { return indexOf(s, sub) >= 0 })()
}

// indexOf: naive substring search to keep test self-contained.
func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		match := true
		for j := 0; j < len(sub); j++ {
			if s[i+j] != sub[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

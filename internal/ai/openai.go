package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

type Client struct {
	client *openai.Client
}

// SearchParams holds parsed search criteria from user prompt
type SearchParams struct {
	Keywords   []string `json:"keywords"`
	Topics     []string `json:"topics"`
	MinStars   int      `json:"min_stars"`
	MaxStars   int      `json:"max_stars"`
	Language   string   `json:"language"`
	Limit      int      `json:"limit"`
	SortBy     string   `json:"sort_by"` // stars, updated, created
	TimeFrame  string   `json:"time_frame"` // recent, week, month, year
}

func New(apiKey string) *Client {
	client := openai.NewClient(option.WithAPIKey(apiKey))
	return &Client{client: &client}
}

// ParseSearchPrompt uses AI to extract search parameters from natural language
func (c *Client) ParseSearchPrompt(ctx context.Context, prompt string) (*SearchParams, error) {
	systemPrompt := `You are a GitHub repository search assistant. Parse the user's request and extract search parameters as JSON.

Output ONLY valid JSON with these fields:
- keywords: array of search keywords (e.g. ["llm", "cli", "openai"])
- topics: array of GitHub topics to search (e.g. ["ai", "machine-learning", "llm"])
- min_stars: minimum stars (default 10)
- max_stars: maximum stars (default 1000)
- language: programming language (default "go")
- limit: number of repos to return (default 4, max 10)
- sort_by: "stars", "updated", or "created" (default "stars")
- time_frame: "recent" (2 weeks), "month", "3months", "6months", "year" (default "6months")

Examples:
"find go repos with llm and cli, less than 500 stars" -> {"keywords":["llm","cli"],"topics":["llm","cli"],"min_stars":10,"max_stars":500,"language":"go","limit":4,"sort_by":"stars","time_frame":"6months"}
"show me ai repos updated recently" -> {"keywords":["ai"],"topics":["ai","artificial-intelligence"],"min_stars":10,"max_stars":1000,"language":"go","limit":4,"sort_by":"updated","time_frame":"recent"}`

	resp, err := c.client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage(systemPrompt),
			openai.UserMessage(prompt),
		},
		Model: openai.ChatModelGPT4oMini,
	})
	if err != nil {
		return nil, fmt.Errorf("openai error: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no response from AI")
	}

	content := resp.Choices[0].Message.Content
	// Clean up response - remove markdown code blocks if present
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	var params SearchParams
	if err := json.Unmarshal([]byte(content), &params); err != nil {
		return nil, fmt.Errorf("failed to parse AI response: %w", err)
	}

	// Apply defaults
	if params.MinStars == 0 {
		params.MinStars = 10
	}
	if params.MaxStars == 0 {
		params.MaxStars = 1000
	}
	if params.Language == "" {
		params.Language = "go"
	}
	if params.Limit == 0 {
		params.Limit = 4
	}
	if params.Limit > 10 {
		params.Limit = 10
	}
	if params.SortBy == "" {
		params.SortBy = "stars"
	}
	if params.TimeFrame == "" {
		params.TimeFrame = "6months"
	}

	return &params, nil
}

// FormatRepoResponse generates a nice message for found repos
func (c *Client) FormatRepoResponse(ctx context.Context, repos []RepoInfo, query string) (string, error) {
	if len(repos) == 0 {
		return "🔍 По вашему запросу ничего не найдено. Попробуйте изменить критерии поиска.", nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("🔍 <b>Найдено по запросу:</b> <i>%s</i>\n\n", query))

	for i, repo := range repos {
		sb.WriteString(fmt.Sprintf("<b>%d.</b> <a href=\"%s\">%s</a>\n", i+1, repo.URL, repo.FullName))
		sb.WriteString(fmt.Sprintf("   ⭐ %d  |  🍴 %d\n", repo.Stars, repo.Forks))
		
		desc := repo.Description
		if len(desc) > 150 {
			desc = desc[:147] + "..."
		}
		if desc != "" {
			sb.WriteString(fmt.Sprintf("   📝 %s\n", desc))
		}
		
		if len(repo.Topics) > 0 {
			topics := repo.Topics
			if len(topics) > 4 {
				topics = topics[:4]
			}
			sb.WriteString(fmt.Sprintf("   🏷 %s\n", strings.Join(topics, ", ")))
		}
		sb.WriteString("\n")
	}

	return sb.String(), nil
}

// RepoInfo is a simplified repo struct for AI responses
type RepoInfo struct {
	Name        string
	FullName    string
	URL         string
	Description string
	Stars       int
	Forks       int
	Topics      []string
}

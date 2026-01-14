# 🔍 Go Repo Finder

A Telegram bot that discovers hidden gem Go repositories related to AI/ML using intelligent search powered by OpenAI GPT-4.

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/license-MIT-blue.svg)

## 🌟 Features

### 🤖 AI-Powered Search
- **Natural Language Queries**: Just describe what you're looking for in plain English
- **Smart Parameter Extraction**: GPT-4o-mini parses your request and finds the best matches
- **Instant Results**: Get 3-4 curated repositories in seconds

**Example queries:**
```
"find llm cli tools with less than 500 stars"
"show me ai agents libraries"
"rag vector database tools"
```

### ⚙️ Automated Digest Delivery
- **Scheduled Updates**: Configure automatic repository recommendations
- **Customizable Filters**: Set keywords, topics, star range, and time frame
- **Smart Deduplication**: Never see the same repository twice

### 🎯 Hidden Gems Focus
Specifically designed to discover:
- **Emerging projects** (10-1,000 stars)
- **Recently created** repositories (last 6 months)
- **Actively maintained** (updated within 2 weeks)
- **AI/ML focused** Go projects

## 🚀 Quick Start

### Prerequisites
- Go 1.21 or higher
- Telegram account
- OpenAI API key (for AI search)
- GitHub token (optional, increases API rate limits)

### Installation

1. **Clone the repository**
```bash
git clone https://github.com/yourusername/go-repo-finder.git
cd go-repo-finder
```

2. **Install dependencies**
```bash
go mod download
```

3. **Configure environment**
```bash
cp .env.example .env
# Edit .env with your tokens
```

4. **Run the bot**
```bash
go run cmd/bot/main.go
```

Or build and run:
```bash
go build -o go-repo-finder cmd/bot/main.go
./go-repo-finder
```

### 🔑 Getting API Keys

**Telegram Bot Token:**
1. Message [@BotFather](https://t.me/BotFather) on Telegram
2. Send `/newbot` and follow instructions
3. Copy the token to `.env`

**Telegram Chat ID:**
1. Message [@userinfobot](https://t.me/userinfobot)
2. Copy your chat ID to `.env`

**OpenAI API Key:**
1. Visit [OpenAI Platform](https://platform.openai.com/api-keys)
2. Create a new API key
3. Add to `.env`

**GitHub Token** (optional):
1. Visit [GitHub Settings](https://github.com/settings/tokens)
2. Generate a new token with `public_repo` scope
3. Add to `.env`

## ⚙️ Configuration

Create a `.env` file in the project root:

```env
# Required
TELEGRAM_BOT_TOKEN=your_bot_token_here
TELEGRAM_CHAT_ID=your_chat_id_here

# Optional (but recommended)
OPENAI_API_KEY=your_openai_key_here
GITHUB_TOKEN=your_github_token_here

# Optional settings
CRON_SCHEDULE=0 9,18 * * *  # Default: 9 AM and 6 PM daily
DB_PATH=repos.db             # Default: repos.db
```

### Cron Schedule Format
```
┌───────────── minute (0-59)
│ ┌───────────── hour (0-23)
│ │ ┌───────────── day of month (1-31)
│ │ │ ┌───────────── month (1-12)
│ │ │ │ ┌───────────── day of week (0-6)
│ │ │ │ │
0 9,18 * * *  # Runs at 9:00 and 18:00 every day
```

## 📖 Usage

### Commands

- `/start` - Welcome message and bot description
- `/search <query>` - Search for repositories
- `/settings` - Configure automated digest settings
- `/help` - Show help message
- **Any text** - Automatically searches using AI

### Bot Settings

Access settings via the `/settings` command or ⚙️ button:

- **🔴/🟢 Toggle** - Enable/disable automated digest
- **🔑 Keywords** - Set search keywords (e.g., `ai, llm, rag`)
- **🏷 Topics** - GitHub topics to search (e.g., `machine-learning, gpt`)
- **⭐ Stars Range** - Min/max stars (default: 10-1000)
- **⏰ Schedule** - Cron schedule for delivery
- **📊 Repos Count** - Number of repos per message (1-5)

### Example Interaction

```
You: find go libraries for building llm applications

Bot: 🔍 Found for query: find go libraries for building llm applications

1. langchaingo
   ⭐ 234 | 🍴 45
   📝 Go port of LangChain for building LLM applications
   🏷 llm, langchain, gpt, ai

2. go-gpt3
   ⭐ 156 | 🍴 23
   📝 OpenAI GPT-3 API wrapper for Go
   🏷 openai, gpt-3, ai, llm
   
...
```

## 🏗️ Architecture

```
go-repo-finder/
├── cmd/
│   └── bot/
│       └── main.go          # Application entry point
├── config/
│   └── config.go            # Configuration from environment
├── internal/
│   ├── ai/
│   │   └── openai.go        # OpenAI client for query parsing
│   ├── github/
│   │   └── client.go        # GitHub API client with filters
│   ├── telegram/
│   │   └── bot.go           # Telegram bot logic + handlers
│   ├── storage/
│   │   └── sqlite.go        # SQLite storage (pure Go, no CGO)
│   └── scheduler/
│       └── cron.go          # Cron job scheduler
├── .env                     # Environment configuration
├── .env.example             # Example configuration
├── go.mod                   # Go module dependencies
└── README.md                # This file
```

## 🛠️ Tech Stack

- **[Go 1.21+](https://go.dev/)** - Modern, fast, and reliable
- **[go-telegram/bot](https://github.com/go-telegram/bot)** - Telegram Bot API client
- **[google/go-github](https://github.com/google/go-github)** - GitHub API v3 client
- **[openai/openai-go](https://github.com/openai/openai-go)** - Official OpenAI Go SDK
- **[robfig/cron](https://github.com/robfig/cron)** - Cron job scheduler
- **[modernc.org/sqlite](https://modernc.org/sqlite)** - Pure Go SQLite (no CGO!)
- **[godotenv](https://github.com/joho/godotenv)** - Load environment variables

## 🔧 Development

### Running in Development Mode

```bash
# Regular mode (waits for cron schedule)
go run cmd/bot/main.go

# Immediate send mode (skip cron wait)
go run cmd/bot/main.go -now
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Verbose output
go test -v ./...
```

### Code Style

This project follows [Effective Go](https://go.dev/doc/effective_go) guidelines:
- Standard `gofmt` formatting
- MixedCaps for exported names
- Proper error handling (no panic)
- Idiomatic Go patterns

Format code before committing:
```bash
go fmt ./...
```

## 🎯 Search Criteria

Default repository filters:
- **Language**: Go
- **Stars**: 10-1,000 (hidden gems)
- **Created**: Last 6 months
- **Updated**: Last 2 weeks
- **Topics**: ai, llm, machine-learning, openai, gpt, langchain, rag, embeddings, vector-database, etc.

All criteria are customizable via bot settings.

## 🐛 Troubleshooting

### Bot doesn't respond
- Check `TELEGRAM_BOT_TOKEN` and `TELEGRAM_CHAT_ID` in `.env`
- Ensure bot is running: `ps aux | grep go-repo-finder`
- Check logs for error messages

### AI search not working
- Verify `OPENAI_API_KEY` is set and valid
- Check OpenAI API quota: https://platform.openai.com/usage
- Bot will fall back to simple search if AI is unavailable

### GitHub rate limit errors
- Add `GITHUB_TOKEN` to `.env` (increases limit from 60 to 5,000 requests/hour)
- Reduce search frequency in cron schedule

### Database errors
- Check `DB_PATH` is writable
- Delete `repos.db` to reset database (will lose history)

## 📝 License

MIT License - feel free to use this project for any purpose.

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 🌟 Star History

If you find this project useful, please consider giving it a star ⭐

## 📧 Contact

For questions or suggestions, please open an issue on GitHub.

---

**Built with ❤️ using Go and AI**

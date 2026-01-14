# AGENTS.md

## Project Overview

Go Repo Finder - Telegram бот для поиска hidden gems Go репозиториев связанных с AI.
Использует GitHub Search API для поиска недавно созданных, активно разрабатываемых репозиториев с ограниченным количеством звёзд.

### Tech Stack

- Go 1.21+
- github.com/go-telegram/bot - Telegram Bot API
- github.com/google/go-github/v80 - GitHub API client
- github.com/robfig/cron/v3 - Планировщик задач
- modernc.org/sqlite - SQLite для хранения истории (pure Go, без CGO)
- github.com/joho/godotenv - Загрузка .env
- github.com/openai/openai-go/v3 - OpenAI API для AI поиска

### Architecture

```
cmd/bot/main.go          - Entry point
config/config.go         - Конфигурация из env
internal/
  ai/openai.go           - OpenAI client для парсинга промптов
  github/client.go       - GitHub API client с фильтрацией
  telegram/bot.go        - Telegram bot логика + inline keyboards
  storage/sqlite.go      - SQLite хранилище + user settings
  scheduler/cron.go      - Cron планировщик
```

## Features

### 1. AI-powered поиск репозиториев

- Пользователь пишет запрос на естественном языке
- AI (GPT-4o-mini) парсит запрос и извлекает параметры поиска
- Бот ищет подходящие репозитории на GitHub
- Выдает 3-4 результата одним сообщением

Примеры запросов:
- "найди репо с llm и cli, менее 500 звёзд"
- "покажи ai agents библиотеки"
- "rag vector database tools"

### 2. Настройка автоматической рассылки

Через inline keyboard кнопки можно:
- Вкл/выкл автоматическую рассылку
- Настроить ключевые слова и топики
- Изменить диапазон звёзд (hidden gems)
- Установить расписание (cron format)
- Указать количество репо за отправку

## Commands

- `/start` - приветствие и описание
- `/search <запрос>` - поиск репозиториев
- `/settings` - меню настроек рассылки
- `/help` - справка
- Любой текст - AI поиск

## Dev Environment Tips

```bash
# Копировать .env.example в .env и заполнить токены
cp .env.example .env

# Получить Chat ID: отправить сообщение @userinfobot в Telegram
# Создать бота: @BotFather -> /newbot
# GitHub token (опционально): https://github.com/settings/tokens
# OpenAI API key: https://platform.openai.com/api-keys
```

## Build & Run Commands

```bash
# Установка зависимостей
go mod download

# Запуск в режиме разработки
go run cmd/bot/main.go

# Запуск с немедленной отправкой (без ожидания расписания)
go run cmd/bot/main.go -now

# Сборка бинарника
go build -o go-repo-finder cmd/bot/main.go

# Запуск бинарника
./go-repo-finder
```

## Configuration

Переменные окружения (или .env файл):

- `TELEGRAM_BOT_TOKEN` - обязательно
- `TELEGRAM_CHAT_ID` - обязательно  
- `GITHUB_TOKEN` - опционально (увеличивает лимит API)
- `OPENAI_API_KEY` - опционально (для AI поиска)
- `CRON_SCHEDULE` - по умолчанию "0 9,18 * * *"
- `DB_PATH` - по умолчанию "repos.db"

## Search Criteria

Репозитории фильтруются по:

- Язык: Go
- Звёзды: 10-1000 (hidden gems, настраивается)
- Создан: последние 6 месяцев
- Обновлён: последние 2 недели
- Топики: ai, llm, machine-learning, openai, gpt, langchain, etc.

## Code Style Guidelines

- Стандартный Go style (gofmt)
- Пакеты в internal/ для приватного кода
- Конфигурация через environment variables
- Graceful shutdown через signal.NotifyContext

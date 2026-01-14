package telegram

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/timoelsesser/go-repo-finder/internal/ai"
	gh "github.com/timoelsesser/go-repo-finder/internal/github"
	"github.com/timoelsesser/go-repo-finder/internal/storage"
)

type Bot struct {
	bot       *bot.Bot
	chatID    int64
	ai        *ai.Client
	github    *gh.Client
	storage   *storage.Storage
	onSettingsChange func(chatID int64, settings *storage.UserSettings)
}

func New(token string, chatID string, aiClient *ai.Client, ghClient *gh.Client, store *storage.Storage) (*Bot, error) {
	id, err := strconv.ParseInt(chatID, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid chat ID: %w", err)
	}

	b := &Bot{
		chatID:  id,
		ai:      aiClient,
		github:  ghClient,
		storage: store,
	}

	opts := []bot.Option{
		bot.WithDefaultHandler(b.defaultHandler),
		bot.WithCallbackQueryDataHandler("settings", bot.MatchTypePrefix, b.settingsCallback),
		bot.WithCallbackQueryDataHandler("toggle", bot.MatchTypePrefix, b.toggleCallback),
		bot.WithCallbackQueryDataHandler("edit", bot.MatchTypePrefix, b.editCallback),
	}

	tgBot, err := bot.New(token, opts...)
	if err != nil {
		return nil, err
	}

	b.bot = tgBot

	// Register command handlers
	b.bot.RegisterHandler(bot.HandlerTypeMessageText, "/start", bot.MatchTypeExact, b.startHandler)
	b.bot.RegisterHandler(bot.HandlerTypeMessageText, "/settings", bot.MatchTypeExact, b.settingsHandler)
	b.bot.RegisterHandler(bot.HandlerTypeMessageText, "/search", bot.MatchTypePrefix, b.searchHandler)
	b.bot.RegisterHandler(bot.HandlerTypeMessageText, "/help", bot.MatchTypeExact, b.helpHandler)

	return b, nil
}

// SetOnSettingsChange sets callback for when settings change
func (b *Bot) SetOnSettingsChange(fn func(chatID int64, settings *storage.UserSettings)) {
	b.onSettingsChange = fn
}

func (b *Bot) Start(ctx context.Context) {
	b.bot.Start(ctx)
}

// Reply keyboard with settings button
func (b *Bot) getMainKeyboard() *models.ReplyKeyboardMarkup {
	return &models.ReplyKeyboardMarkup{
		Keyboard: [][]models.KeyboardButton{
			{
				{Text: "⚙️ Настройки"},
				{Text: "❓ Помощь"},
			},
		},
		ResizeKeyboard: true,
		IsPersistent:   true,
	}
}

func (b *Bot) startHandler(ctx context.Context, tg *bot.Bot, update *models.Update) {
	text := `🤖 <b>GOsearchrepo Bot</b>

Я помогу найти интересные Go репозитории связанные с AI!

<b>Что я умею:</b>
• 🔍 Искать репозитории по вашему описанию
• ⚙️ Настраивать автоматическую рассылку
• 📊 Фильтровать по звёздам, топикам и времени

Просто напишите что ищете, например:
<i>"найди репо с llm и cli, менее 500 звёзд"</i>

Используйте реплай кнопку ниже для доступа к настройкам 👇 /settings`

	tg.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:      update.Message.Chat.ID,
		Text:        text,
		ParseMode:   models.ParseModeHTML,
		ReplyMarkup: b.getMainKeyboard(),
	})
}

func (b *Bot) helpHandler(ctx context.Context, tg *bot.Bot, update *models.Update) {
	text := `📖 <b>Справка</b>

<b>Поиск репозиториев:</b>
Просто напишите что ищете!
Примеры:
• <i>найди cli утилиты для работы с openai</i>
• <i>репозитории с rag и векторными базами</i>
• <i>llm agents менее 200 звёзд</i>

<b>Настройки рассылки:</b>
Нажмите кнопку ⚙️ Настройки внизу

Вы можете настроить:
• Вкл/выкл автоматическую рассылку
• Ключевые слова и топики
• Диапазон звёзд (hidden gems)
• Время отправки
• Количество репозиториев

<b>Как это работает:</b>
Бот использует AI для понимания вашего запроса и ищет подходящие репозитории на GitHub.`

	tg.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:      update.Message.Chat.ID,
		Text:        text,
		ParseMode:   models.ParseModeHTML,
		ReplyMarkup: b.getMainKeyboard(),
	})
}

func (b *Bot) searchHandler(ctx context.Context, tg *bot.Bot, update *models.Update) {
	query := strings.TrimPrefix(update.Message.Text, "/search")
	query = strings.TrimSpace(query)

	if query == "" {
		tg.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: update.Message.Chat.ID,
			Text:   "❓ Укажите что искать. Например:\n/search llm cli tools\nили\n/search rag vector database",
		})
		return
	}

	b.handleSearch(ctx, tg, update.Message.Chat.ID, query)
}

func (b *Bot) defaultHandler(ctx context.Context, tg *bot.Bot, update *models.Update) {
	if update.Message == nil || update.Message.Text == "" {
		return
	}

	// Ignore commands handled elsewhere
	if strings.HasPrefix(update.Message.Text, "/") {
		return
	}

	chatID := update.Message.Chat.ID
	text := update.Message.Text

	// Handle reply keyboard buttons
	switch text {
	case "⚙️ Настройки":
		b.sendSettingsMenu(ctx, tg, chatID, 0)
		return
	case "❓ Помощь":
		b.helpHandler(ctx, tg, update)
		return
	}

	// Check if user is in edit mode
	if field, ok := editStates[chatID]; ok {
		b.handleEditInput(ctx, tg, update, field)
		return
	}

	// Treat any text as search query
	b.handleSearch(ctx, tg, chatID, text)
}

func (b *Bot) handleSearch(ctx context.Context, tg *bot.Bot, chatID int64, query string) {
	// Send "typing" indicator
	tg.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: chatID,
		Text:   "🔍 Ищу репозитории...",
	})

	if b.ai == nil {
		tg.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatID,
			Text:   "⚠️ AI поиск недоступен (не настроен OPENAI_API_KEY)",
		})
		return
	}

	// Parse query with AI
	params, err := b.ai.ParseSearchPrompt(ctx, query)
	if err != nil {
		log.Printf("AI parse error: %v", err)
		tg.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatID,
			Text:   "❌ Не удалось распознать запрос. Попробуйте переформулировать.",
		})
		return
	}

	// Convert to GitHub search params
	ghParams := gh.SearchParams{
		Keywords:  params.Keywords,
		Topics:    params.Topics,
		MinStars:  params.MinStars,
		MaxStars:  params.MaxStars,
		Language:  params.Language,
		Limit:     params.Limit,
		SortBy:    params.SortBy,
		TimeFrame: params.TimeFrame,
	}

	// Search GitHub
	repos, err := b.github.SearchWithParams(ctx, ghParams)
	if err != nil {
		log.Printf("GitHub search error: %v", err)
		tg.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatID,
			Text:   "❌ Ошибка поиска на GitHub. Попробуйте позже.",
		})
		return
	}

	// Convert to AI format
	var repoInfos []ai.RepoInfo
	for _, r := range repos {
		repoInfos = append(repoInfos, ai.RepoInfo{
			Name:        r.Name,
			FullName:    r.FullName,
			URL:         r.URL,
			Description: r.Description,
			Stars:       r.Stars,
			Forks:       r.Forks,
			Topics:      r.Topics,
		})
	}

	// Format response
	response, _ := b.ai.FormatRepoResponse(ctx, repoInfos, query)

	tg.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:    chatID,
		Text:      response,
		ParseMode: models.ParseModeHTML,
		LinkPreviewOptions: &models.LinkPreviewOptions{
			IsDisabled: bot.True(),
		},
	})
}

func (b *Bot) settingsHandler(ctx context.Context, tg *bot.Bot, update *models.Update) {
	chatID := update.Message.Chat.ID
	b.sendSettingsMenu(ctx, tg, chatID, 0)
}

func (b *Bot) sendSettingsMenu(ctx context.Context, tg *bot.Bot, chatID int64, messageID int) {
	settings, err := b.storage.GetUserSettings(chatID)
	if err != nil {
		log.Printf("Error getting settings: %v", err)
		settings = storage.DefaultSettings(chatID)
	}

	statusEmoji := "🔴"
	statusText := "Выключена"
	if settings.AutoSendOn {
		statusEmoji = "🟢"
		statusText = "Включена"
	}

	text := fmt.Sprintf(`⚙️ <b>Настройки рассылки</b>

%s <b>Статус:</b> %s

🔑 <b>Ключевые слова:</b>
%s

🏷 <b>Топики:</b>
%s

⭐ <b>Звёзды:</b> %d - %d
⏰ <b>Расписание:</b> %s
📊 <b>Репо за раз:</b> %d`,
		statusEmoji, statusText,
		strings.Join(settings.Keywords, ", "),
		strings.Join(settings.Topics, ", "),
		settings.MinStars, settings.MaxStars,
		settings.CronSchedule,
		settings.ReposPerSend,
	)

	toggleText := "🔴 Выключить"
	if !settings.AutoSendOn {
		toggleText = "🟢 Включить"
	}

	keyboard := &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				{Text: toggleText, CallbackData: "toggle:auto"},
			},
			{
				{Text: "🔑 Ключевые слова", CallbackData: "edit:keywords"},
				{Text: "🏷 Топики", CallbackData: "edit:topics"},
			},
			{
				{Text: "⭐ Мин. звёзд", CallbackData: "edit:minstars"},
				{Text: "⭐ Макс. звёзд", CallbackData: "edit:maxstars"},
			},
			{
				{Text: "⏰ Расписание", CallbackData: "edit:schedule"},
				{Text: "📊 Кол-во репо", CallbackData: "edit:count"},
			},
			{
				{Text: "🔄 Сбросить настройки", CallbackData: "settings:reset"},
			},
		},
	}

	if messageID > 0 {
		tg.EditMessageText(ctx, &bot.EditMessageTextParams{
			ChatID:      chatID,
			MessageID:   messageID,
			Text:        text,
			ParseMode:   models.ParseModeHTML,
			ReplyMarkup: keyboard,
		})
	} else {
		tg.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:      chatID,
			Text:        text,
			ParseMode:   models.ParseModeHTML,
			ReplyMarkup: keyboard,
		})
	}
}

func (b *Bot) settingsCallback(ctx context.Context, tg *bot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}

	chatID := update.CallbackQuery.Message.Message.Chat.ID
	messageID := update.CallbackQuery.Message.Message.ID
	data := update.CallbackQuery.Data

	switch data {
	case "settings:back":
		b.sendSettingsMenu(ctx, tg, chatID, messageID)
	case "settings:reset":
		settings := storage.DefaultSettings(chatID)
		if err := b.storage.SaveUserSettings(settings); err != nil {
			log.Printf("Error saving settings: %v", err)
		}
		b.notifySettingsChange(chatID, settings)
		tg.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
			CallbackQueryID: update.CallbackQuery.ID,
			Text:            "✅ Настройки сброшены",
		})
		b.sendSettingsMenu(ctx, tg, chatID, messageID)
	}
}

func (b *Bot) toggleCallback(ctx context.Context, tg *bot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}

	chatID := update.CallbackQuery.Message.Message.Chat.ID
	messageID := update.CallbackQuery.Message.Message.ID
	data := update.CallbackQuery.Data

	settings, err := b.storage.GetUserSettings(chatID)
	if err != nil {
		log.Printf("Error getting settings: %v", err)
		return
	}

	switch data {
	case "toggle:auto":
		settings.AutoSendOn = !settings.AutoSendOn
		if err := b.storage.SaveUserSettings(settings); err != nil {
			log.Printf("Error saving settings: %v", err)
		}
		b.notifySettingsChange(chatID, settings)

		status := "выключена"
		if settings.AutoSendOn {
			status = "включена"
		}
		tg.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
			CallbackQueryID: update.CallbackQuery.ID,
			Text:            fmt.Sprintf("Рассылка %s", status),
		})
		b.sendSettingsMenu(ctx, tg, chatID, messageID)
	}
}

// Store for tracking edit states
var editStates = make(map[int64]string)

func (b *Bot) editCallback(ctx context.Context, tg *bot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}

	chatID := update.CallbackQuery.Message.Message.Chat.ID
	data := update.CallbackQuery.Data

	field := strings.TrimPrefix(data, "edit:")

	var prompt string
	switch field {
	case "keywords":
		prompt = "🔑 Введите ключевые слова через запятую:\nНапример: ai, llm, openai, gpt"
	case "topics":
		prompt = "🏷 Введите топики через запятую:\nНапример: ai, machine-learning, llm, chatgpt"
	case "minstars":
		prompt = "⭐ Введите минимальное количество звёзд:\nНапример: 10"
	case "maxstars":
		prompt = "⭐ Введите максимальное количество звёзд:\nНапример: 1000"
	case "schedule":
		prompt = "⏰ Введите расписание в формате cron:\nНапример: 0 9,18 * * * (9:00 и 18:00)\nИли: 0 12 * * * (каждый день в 12:00)"
	case "count":
		prompt = "📊 Введите количество репозиториев (1-5):\nНапример: 3"
	default:
		return
	}

	editStates[chatID] = field

	keyboard := &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: "❌ Отмена", CallbackData: "settings:back"}},
		},
	}

	tg.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
		CallbackQueryID: update.CallbackQuery.ID,
	})

	tg.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:      chatID,
		Text:        prompt,
		ReplyMarkup: keyboard,
	})
}

func (b *Bot) handleEditInput(ctx context.Context, tg *bot.Bot, update *models.Update, field string) {
	chatID := update.Message.Chat.ID
	text := strings.TrimSpace(update.Message.Text)

	// Clear edit state
	delete(editStates, chatID)

	settings, err := b.storage.GetUserSettings(chatID)
	if err != nil {
		log.Printf("Error getting settings: %v", err)
		return
	}

	var responseText string
	switch field {
	case "keywords":
		keywords := strings.Split(text, ",")
		for i := range keywords {
			keywords[i] = strings.TrimSpace(keywords[i])
		}
		settings.Keywords = keywords
		responseText = "✅ Ключевые слова обновлены"
	case "topics":
		topics := strings.Split(text, ",")
		for i := range topics {
			topics[i] = strings.TrimSpace(topics[i])
		}
		settings.Topics = topics
		responseText = "✅ Топики обновлены"
	case "minstars":
		val, err := strconv.Atoi(text)
		if err != nil || val < 0 {
			responseText = "❌ Неверное значение. Введите число >= 0"
		} else {
			settings.MinStars = val
			responseText = "✅ Минимум звёзд обновлён"
		}
	case "maxstars":
		val, err := strconv.Atoi(text)
		if err != nil || val < 1 {
			responseText = "❌ Неверное значение. Введите число >= 1"
		} else {
			settings.MaxStars = val
			responseText = "✅ Максимум звёзд обновлён"
		}
	case "schedule":
		settings.CronSchedule = text
		responseText = "✅ Расписание обновлено"
	case "count":
		val, err := strconv.Atoi(text)
		if err != nil || val < 1 || val > 5 {
			responseText = "❌ Введите число от 1 до 5"
		} else {
			settings.ReposPerSend = val
			responseText = "✅ Количество репозиториев обновлено"
		}
	}

	if err := b.storage.SaveUserSettings(settings); err != nil {
		log.Printf("Error saving settings: %v", err)
		responseText = "❌ Ошибка сохранения"
	}
	b.notifySettingsChange(chatID, settings)

	tg.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: chatID,
		Text:   responseText,
	})

	// Show updated settings menu
	b.sendSettingsMenu(ctx, tg, chatID, 0)
}

func (b *Bot) notifySettingsChange(chatID int64, settings *storage.UserSettings) {
	if b.onSettingsChange != nil {
		b.onSettingsChange(chatID, settings)
	}
}

func (b *Bot) SendRepo(ctx context.Context, repo gh.Repo) error {
	text := formatRepoMessage(repo)

	_, err := b.bot.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:    b.chatID,
		Text:      text,
		ParseMode: models.ParseModeHTML,
		LinkPreviewOptions: &models.LinkPreviewOptions{
			IsDisabled: bot.True(),
		},
	})
	return err
}

func (b *Bot) SendText(ctx context.Context, text string) error {
	_, err := b.bot.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:    b.chatID,
		Text:      text,
		ParseMode: models.ParseModeHTML,
	})
	return err
}

func formatRepoMessage(repo gh.Repo) string {
	desc := repo.Description
	if desc == "" {
		desc = "No description"
	}
	if len(desc) > 300 {
		desc = desc[:297] + "..."
	}

	return fmt.Sprintf(
		`🔥 <b>Go Hidden Gem</b>

📦 <b>%s</b>
⭐ %d  |  🍴 %d  |  📅 %s

📝 %s

🏷 <i>%s</i>

🔗 <a href="%s">%s</a>`,
		repo.Name,
		repo.Stars,
		repo.Forks,
		repo.CreatedAt.Format("2006-01-02"),
		desc,
		repo.TopicsString(),
		repo.URL,
		repo.FullName,
	)
}

package bot

import (
	"fmt"
	"log"
	"strings"
	"time"

	"funtime-telegram-bot/internal/api"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Bot struct {
	api    *tgbotapi.BotAPI
	client *api.Client
}

func New(token string, apiClient *api.Client) (*Bot, error) {
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, err
	}
	log.Printf("[TG Bot] Authorized as %s", bot.Self.UserName)
	return &Bot{api: bot, client: apiClient}, nil
}

func (b *Bot) Start() {
	log.Println("[TG Bot] Starting polling...")
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 30

	updates := b.api.GetUpdatesChan(u)
	for update := range updates {
		if update.Message != nil {
			b.handleMessage(update.Message)
		}
	}
}

func (b *Bot) SendNotification(userID int64, message string) {
	msg := tgbotapi.NewMessage(userID, message)
	msg.ParseMode = tgbotapi.ModeHTML
	if _, err := b.api.Send(msg); err != nil {
		log.Printf("[TG Bot] Failed to send to %d: %v", userID, err)
	}
}

func (b *Bot) handleMessage(msg *tgbotapi.Message) {
	if !msg.IsCommand() {
		return
	}

	switch msg.Command() {
	case "start":
		b.handleStart(msg)
	case "help":
		b.handleStart(msg)
	case "mines":
		b.handleMines(msg)
	case "events":
		b.handleEvents(msg)
	case "subscribe":
		b.handleSubscribe(msg)
	case "unsubscribe":
		b.handleUnsubscribe(msg)
	case "subscriptions":
		b.handleSubscriptions(msg)
	default:
		b.sendReply(msg, "Неизвестная команда. Используйте /help")
	}
}

func (b *Bot) handleStart(msg *tgbotapi.Message) {
	text := `🎮 <b>FunTime Tracker Bot</b>

Привет! Я помогу тебе отслеживать шахты и ивенты на серверах FunTime.

<b>Команды:</b>
/mines [сервер] — Текущие шахты
/events [сервер] — Текущие ивенты
/subscribe [сервер] [тип] — Подписка на уведомления
/unsubscribe [сервер] [тип] — Отписка
/subscriptions — Мои подписки
/help — Помощь

<b>Типы подписок:</b>
• all — Все изменения
• mine — Только шахты
• event — Только ивенты

<b>Пример:</b>
/subscribe anarchy1 all`
	b.sendReply(msg, text)
}

func (b *Bot) handleMines(msg *tgbotapi.Message) {
	server := "all"
	if msg.CommandArguments() != "" {
		server = strings.TrimSpace(msg.CommandArguments())
	}

	data, err := b.client.GetMines(server)
	if err != nil {
		b.sendReply(msg, "❌ Ошибка при получении данных о шахтах")
		return
	}

	if len(data.Servers) == 0 {
		b.sendReply(msg, "🔍 Шахты не найдены")
		return
	}

	var sb strings.Builder
	sb.WriteString("⛏ <b>Шахты</b>\n\n")

	for srv, mines := range data.Servers {
		sb.WriteString(fmt.Sprintf("🖥 <b>%s</b>\n", srv))
		for _, mine := range mines {
			rarityEmoji := getRarityEmoji(mine.MineRarity)
			sb.WriteString(fmt.Sprintf("  %s %s — %s", rarityEmoji, mine.MineName, formatRarity(mine.MineRarity)))
			if mine.NextMineRarity != "" && mine.NextMineRarity != mine.MineRarity {
				sb.WriteString(fmt.Sprintf(" → %s", formatRarity(mine.NextMineRarity)))
			}
			if mine.ResetSecondsLeft > 0 {
				sb.WriteString(fmt.Sprintf(" (%s)", formatDuration(time.Duration(mine.ResetSecondsLeft)*time.Second)))
			}
			sb.WriteString("\n")
		}
		sb.WriteString("\n")
	}

	b.sendReply(msg, sb.String())
}

func (b *Bot) handleEvents(msg *tgbotapi.Message) {
	server := "all"
	if msg.CommandArguments() != "" {
		server = strings.TrimSpace(msg.CommandArguments())
	}

	data, err := b.client.GetEvents(server)
	if err != nil {
		b.sendReply(msg, "❌ Ошибка при получении данных об ивентах")
		return
	}

	if len(data.Events) == 0 {
		b.sendReply(msg, "🔍 Ивенты не найдены")
		return
	}

	var sb strings.Builder
	sb.WriteString("🎉 <b>Ивенты</b>\n\n")

	for _, item := range data.Events {
		sb.WriteString(fmt.Sprintf("🖥 <b>%s</b>\n", item.Server))
		for _, event := range item.Events {
			sb.WriteString(fmt.Sprintf("  🏆 %s (%s)\n", event.Name, event.Type))
			if event.StartAt > 0 {
				startTime := time.Unix(event.StartAt/1000, 0)
				sb.WriteString(fmt.Sprintf("    Начало: %s\n", startTime.Format("15:04 02.01.2006")))
			}
			if event.EndAt > 0 {
				endTime := time.Unix(event.EndAt/1000, 0)
				sb.WriteString(fmt.Sprintf("    Конец: %s\n", endTime.Format("15:04 02.01.2006")))
			}
		}
		sb.WriteString("\n")
	}

	b.sendReply(msg, sb.String())
}

func (b *Bot) handleSubscribe(msg *tgbotapi.Message) {
	args := strings.Fields(msg.CommandArguments())
	if len(args) == 0 {
		b.sendReply(msg, "❌ Использование: /subscribe [сервер] [тип]\n\nПример: /subscribe anarchy1 all")
		return
	}

	server := args[0]
	eventType := "all"
	if len(args) > 1 {
		eventType = args[1]
	}

	userID := msg.From.ID
	if err := b.client.Subscribe(userID, server, eventType); err != nil {
		b.sendReply(msg, "❌ Ошибка при создании подписки")
		return
	}

	b.sendReply(msg, fmt.Sprintf("✅ Подписка создана!\n\nСервер: %s\nТип: %s", server, eventType))
}

func (b *Bot) handleUnsubscribe(msg *tgbotapi.Message) {
	args := strings.Fields(msg.CommandArguments())
	if len(args) == 0 {
		b.sendReply(msg, "❌ Использование: /unsubscribe [сервер] [тип]")
		return
	}

	server := args[0]
	eventType := "all"
	if len(args) > 1 {
		eventType = args[1]
	}

	userID := msg.From.ID
	if err := b.client.Unsubscribe(userID, server, eventType); err != nil {
		b.sendReply(msg, "❌ Ошибка при удалении подписки")
		return
	}

	b.sendReply(msg, fmt.Sprintf("✅ Подписка удалена!\n\nСервер: %s\nТип: %s", server, eventType))
}

func (b *Bot) handleSubscriptions(msg *tgbotapi.Message) {
	userID := msg.From.ID
	subs, err := b.client.GetSubscriptions(userID)
	if err != nil {
		b.sendReply(msg, "❌ Ошибка при получении подписок")
		return
	}

	if len(subs) == 0 {
		b.sendReply(msg, "📋 У вас нет активных подписок")
		return
	}

	var sb strings.Builder
	sb.WriteString("📋 <b>Ваши подписки:</b>\n\n")
	for i, sub := range subs {
		sb.WriteString(fmt.Sprintf("%d. Сервер: %v | Тип: %v\n", i+1, sub["server"], sub["event_type"]))
	}

	b.sendReply(msg, sb.String())
}

func (b *Bot) sendReply(msg *tgbotapi.Message, text string) {
	reply := tgbotapi.NewMessage(msg.Chat.ID, text)
	reply.ParseMode = tgbotapi.ModeHTML
	reply.ReplyToMessageID = msg.MessageID
	if _, err := b.api.Send(reply); err != nil {
		log.Printf("[TG Bot] Send error: %v", err)
	}
}

func getRarityEmoji(rarity string) string {
	switch rarity {
	case "legendary":
		return "💎"
	case "mythical":
		return "🔮"
	default:
		return "⛏"
	}
}

func formatRarity(rarity string) string {
	switch rarity {
	case "legendary":
		return "Легендарная"
	case "mythical":
		return "Мифическая"
	default:
		return "Обычная"
	}
}

func formatDuration(d time.Duration) string {
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
}

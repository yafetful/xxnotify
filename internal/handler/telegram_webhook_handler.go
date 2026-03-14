package handler

import (
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/yafet/xxnotify/internal/service"
)

type TelegramWebhookHandler struct {
	channelSvc *service.ChannelService
}

func NewTelegramWebhookHandler(channelSvc *service.ChannelService) *TelegramWebhookHandler {
	return &TelegramWebhookHandler{channelSvc: channelSvc}
}

type telegramUpdate struct {
	Message *telegramMessage `json:"message"`
}

type telegramMessage struct {
	Chat telegramChat `json:"chat"`
	Text string       `json:"text"`
	From telegramUser `json:"from"`
}

type telegramChat struct {
	ID   int64  `json:"id"`
	Type string `json:"type"`
}

type telegramUser struct {
	FirstName string `json:"first_name"`
	Username  string `json:"username"`
}

func (h *TelegramWebhookHandler) Handle(c echo.Context) error {
	var update telegramUpdate
	if err := c.Bind(&update); err != nil || update.Message == nil {
		return c.NoContent(http.StatusOK)
	}

	msg := update.Message
	botToken := c.QueryParam("bot_token")
	if botToken == "" {
		return c.NoContent(http.StatusOK)
	}

	text := strings.TrimSpace(msg.Text)

	switch {
	case text == "/start":
		h.handleStart(botToken, msg)
	case strings.HasPrefix(text, "xxn-"):
		h.handleBinding(c, botToken, msg, text)
	}

	return c.NoContent(http.StatusOK)
}

func (h *TelegramWebhookHandler) handleStart(botToken string, msg *telegramMessage) {
	name := msg.From.FirstName
	if name == "" {
		name = msg.From.Username
	}

	text := fmt.Sprintf(
		"👋 Hi %s!\n\n"+
			"To bind your Telegram account with xxnotify, "+
			"paste the verification code you received when creating a Telegram channel.\n\n"+
			"The code looks like: `xxn-xxxxxxxx`",
		name,
	)

	sendTelegramReply(botToken, msg.Chat.ID, text)
}

func (h *TelegramWebhookHandler) handleBinding(c echo.Context, botToken string, msg *telegramMessage, code string) {
	pb, err := h.channelSvc.CompleteTelegramBinding(c.Request().Context(), code, msg.Chat.ID)
	if err != nil {
		slog.Warn("binding failed", "code", code, "error", err)
		sendTelegramReply(botToken, msg.Chat.ID,
			"❌ Invalid or expired code. Please create a new Telegram channel in xxnotify to get a fresh code.")
		return
	}

	_ = pb // binding succeeded
	sendTelegramReply(botToken, msg.Chat.ID,
		"✅ Binding successful! Your Telegram channel is now active.\n\nYou will receive notifications here.")
}

func sendTelegramReply(botToken string, chatID int64, text string) {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", botToken)

	req, err := http.NewRequest(http.MethodPost, url, nil)
	if err != nil {
		return
	}

	q := req.URL.Query()
	q.Set("chat_id", fmt.Sprintf("%d", chatID))
	q.Set("text", text)
	q.Set("parse_mode", "Markdown")
	req.URL.RawQuery = q.Encode()

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	resp.Body.Close()
}

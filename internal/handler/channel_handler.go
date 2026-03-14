package handler

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/yafet/xxnotify/internal/service"
)

type ChannelHandler struct {
	channelSvc *service.ChannelService
}

func NewChannelHandler(channelSvc *service.ChannelService) *ChannelHandler {
	return &ChannelHandler{channelSvc: channelSvc}
}

type createChannelRequest struct {
	Name   string                 `json:"name"`
	Type   string                 `json:"type"`
	Config map[string]interface{} `json:"config"`
}

func (h *ChannelHandler) Create(c echo.Context) error {
	userID := c.Get("user_id").(uuid.UUID)

	var req createChannelRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}
	if req.Name == "" || req.Type == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "name and type are required"})
	}

	// Telegram: auto-binding flow (only requires bot_token)
	if req.Type == "telegram" {
		botToken := ""
		if req.Config != nil {
			botToken, _ = req.Config["bot_token"].(string)
		}
		if botToken == "" {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "bot_token is required for telegram channel"})
		}

		// If chat_id is also provided, use the direct flow
		if chatID, ok := req.Config["chat_id"].(string); ok && chatID != "" {
			ch, err := h.channelSvc.Create(c.Request().Context(), userID, req.Name, req.Type, req.Config)
			if err != nil {
				return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
			}
			return c.JSON(http.StatusCreated, ch)
		}

		// Auto-binding flow: create pending channel + verification code
		ch, code, err := h.channelSvc.CreateTelegramChannel(c.Request().Context(), userID, req.Name, botToken)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}

		return c.JSON(http.StatusCreated, map[string]interface{}{
			"channel":  ch,
			"code":     code,
			"message":  "Send this code to your Telegram bot to complete the binding. The code expires in 10 minutes.",
			"status":   "pending",
		})
	}

	// Other channel types: direct creation
	if req.Config == nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "config is required"})
	}

	ch, err := h.channelSvc.Create(c.Request().Context(), userID, req.Name, req.Type, req.Config)
	if err != nil {
		if err == service.ErrUnsupportedChannel {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, ch)
}

func (h *ChannelHandler) List(c echo.Context) error {
	userID := c.Get("user_id").(uuid.UUID)

	channels, err := h.channelSvc.List(c.Request().Context(), userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to list channels"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"channels": channels})
}

func (h *ChannelHandler) Get(c echo.Context) error {
	userID := c.Get("user_id").(uuid.UUID)
	chID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid channel id"})
	}

	ch, err := h.channelSvc.Get(c.Request().Context(), chID, userID)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "channel not found"})
	}

	return c.JSON(http.StatusOK, ch)
}

type updateChannelRequest struct {
	Name      string                 `json:"name"`
	Type      string                 `json:"type"`
	Config    map[string]interface{} `json:"config"`
	IsEnabled *bool                  `json:"is_enabled"`
}

func (h *ChannelHandler) Update(c echo.Context) error {
	userID := c.Get("user_id").(uuid.UUID)
	chID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid channel id"})
	}

	var req updateChannelRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	isEnabled := true
	if req.IsEnabled != nil {
		isEnabled = *req.IsEnabled
	}

	if err := h.channelSvc.Update(c.Request().Context(), chID, userID, req.Name, req.Type, req.Config, isEnabled); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "channel updated"})
}

func (h *ChannelHandler) Delete(c echo.Context) error {
	userID := c.Get("user_id").(uuid.UUID)
	chID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid channel id"})
	}

	if err := h.channelSvc.Delete(c.Request().Context(), chID, userID); err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "channel not found"})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "channel deleted"})
}

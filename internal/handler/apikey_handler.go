package handler

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/yafet/xxnotify/internal/service"
)

type APIKeyHandler struct {
	apikeySvc *service.APIKeyService
}

func NewAPIKeyHandler(apikeySvc *service.APIKeyService) *APIKeyHandler {
	return &APIKeyHandler{apikeySvc: apikeySvc}
}

type createKeyRequest struct {
	Name string `json:"name"`
}

func (h *APIKeyHandler) Create(c echo.Context) error {
	userID := c.Get("user_id").(uuid.UUID)

	var req createKeyRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	rawKey, key, err := h.apikeySvc.Create(c.Request().Context(), userID, req.Name)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to create API key"})
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"key":        rawKey,
		"id":         key.ID,
		"name":       key.Name,
		"key_prefix": key.KeyPrefix,
		"message":    "Save this key now. It will not be shown again.",
	})
}

func (h *APIKeyHandler) List(c echo.Context) error {
	userID := c.Get("user_id").(uuid.UUID)

	keys, err := h.apikeySvc.List(c.Request().Context(), userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to list API keys"})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"keys": keys})
}

func (h *APIKeyHandler) Revoke(c echo.Context) error {
	userID := c.Get("user_id").(uuid.UUID)
	keyID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid key id"})
	}

	if err := h.apikeySvc.Revoke(c.Request().Context(), keyID, userID); err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "API key not found"})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "API key revoked"})
}

func (h *APIKeyHandler) Rotate(c echo.Context) error {
	userID := c.Get("user_id").(uuid.UUID)
	keyID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid key id"})
	}

	rawKey, key, err := h.apikeySvc.Rotate(c.Request().Context(), keyID, userID, "")
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "API key not found"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"key":        rawKey,
		"id":         key.ID,
		"name":       key.Name,
		"key_prefix": key.KeyPrefix,
		"message":    "Save this new key now. The old key has been revoked.",
	})
}


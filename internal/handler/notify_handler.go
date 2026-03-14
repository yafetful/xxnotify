package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/yafet/xxnotify/internal/provider"
	"github.com/yafet/xxnotify/internal/repository"
	"github.com/yafet/xxnotify/internal/service"
)

type NotifyHandler struct {
	notifySvc *service.NotifyService
	logRepo   *repository.DeliveryLogRepo
}

func NewNotifyHandler(notifySvc *service.NotifyService, logRepo *repository.DeliveryLogRepo) *NotifyHandler {
	return &NotifyHandler{notifySvc: notifySvc, logRepo: logRepo}
}

type notifyJSONRequest struct {
	Message  string   `json:"message"`
	Title    string   `json:"title"`
	Priority string   `json:"priority"`
	Channels []string `json:"channels"`
}

func (h *NotifyHandler) Send(c echo.Context) error {
	userID := c.Get("user_id").(uuid.UUID)

	req := service.NotifyRequest{
		Priority: "normal",
	}

	contentType := c.Request().Header.Get("Content-Type")

	if strings.HasPrefix(contentType, "multipart/form-data") {
		req.Message = c.FormValue("message")
		req.Title = c.FormValue("title")
		if p := c.FormValue("priority"); p != "" {
			req.Priority = p
		}
		if ch := c.FormValue("channels"); ch != "" {
			req.Channels = strings.Split(ch, ",")
		}

		file, err := c.FormFile("file")
		if err == nil {
			src, err := file.Open()
			if err != nil {
				return c.JSON(http.StatusBadRequest, map[string]string{"error": "failed to read uploaded file"})
			}
			defer src.Close()

			req.Media = &provider.Media{
				Filename:    file.Filename,
				ContentType: file.Header.Get("Content-Type"),
				Reader:      src,
				Size:        file.Size,
			}
		}
	} else {
		var jsonReq notifyJSONRequest
		if err := c.Bind(&jsonReq); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		}
		req.Message = jsonReq.Message
		req.Title = jsonReq.Title
		req.Channels = jsonReq.Channels
		if jsonReq.Priority != "" {
			req.Priority = jsonReq.Priority
		}
	}

	if req.Message == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "message is required"})
	}

	results, err := h.notifySvc.Send(c.Request().Context(), userID, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"results": results,
	})
}

func (h *NotifyHandler) Logs(c echo.Context) error {
	userID := c.Get("user_id").(uuid.UUID)

	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	offset, _ := strconv.Atoi(c.QueryParam("offset"))

	logs, err := h.logRepo.ListByUser(c.Request().Context(), userID, limit, offset)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to list logs"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"logs": logs})
}

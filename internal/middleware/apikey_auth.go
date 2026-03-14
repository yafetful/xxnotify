package middleware

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/yafet/xxnotify/internal/service"
)

func APIKeyAuth(apikeySvc *service.APIKeyService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			key := c.Request().Header.Get("X-API-Key")
			if key == "" {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "missing X-API-Key header"})
			}

			apiKey, err := apikeySvc.Authenticate(c.Request().Context(), key)
			if err != nil {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid API key"})
			}

			c.Set("user_id", apiKey.UserID)
			return next(c)
		}
	}
}

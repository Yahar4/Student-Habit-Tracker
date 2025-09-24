package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/labstack/echo/v4"
)

func AutoRefresh(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		// Пропускаем сам refresh-эндпоинт
		if c.Path() == "/auth/refresh" {
			return next(c)
		}

		// Читаем и сохраняем тело запроса (для повтора)
		var bodyCopy []byte
		if c.Request().Body != nil {
			bodyCopy, _ = io.ReadAll(c.Request().Body)
			c.Request().Body = io.NopCloser(bytes.NewBuffer(bodyCopy))
		}

		// Выполняем основной хендлер
		err := next(c)

		// Если ошибки нет или это не 401 — возвращаем как есть
		if err == nil || c.Response().Status != http.StatusUnauthorized || !isJWTError(err) {
			return err
		}

		// Готовим запрос на /auth/refresh
		refreshReq := c.Request().Clone(c.Request().Context())
		refreshReq.Method = http.MethodPost
		refreshReq.URL.Path = "/auth/refresh"
		refreshReq.RequestURI = ""
		refreshReq.Header.Del("Authorization")

		// Выполняем запрос через Echo (внутренний вызов)
		rec := httptest.NewRecorder()
		c.Echo().ServeHTTP(rec, refreshReq)

		// Если неуспешно — сообщаем клиенту
		if rec.Code != http.StatusOK {
			return c.JSON(http.StatusUnauthorized, map[string]string{
				"error":   "session_expired",
				"message": "Please log in again",
			})
		}

		// Извлекаем новый access_token
		var refreshResp struct {
			AccessToken string `json:"access_token"`
		}
		if err := json.NewDecoder(rec.Body).Decode(&refreshResp); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"error": "failed to parse refresh response",
			})
		}

		// Обновляем Authorization заголовок
		c.Request().Header.Set("Authorization", "Bearer "+refreshResp.AccessToken)

		// Восстанавливаем тело запроса
		c.Request().Body = io.NopCloser(bytes.NewBuffer(bodyCopy))

		// Повторно вызываем основной хендлер
		return next(c)
	}
}

// Простейшая эвристика, чтобы понять, что ошибка связана с JWT
func isJWTError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "token") || strings.Contains(msg, "jwt") || strings.Contains(msg, "unauthorized")
}

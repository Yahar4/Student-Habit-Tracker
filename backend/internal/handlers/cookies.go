package handlers

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
)

func setRefreshTokenCookie(c echo.Context, refreshToken string) {
	cookie := new(http.Cookie)

	cookie.Name = "refresh_token"
	cookie.Value = refreshToken
	cookie.HttpOnly = true
	cookie.Secure = false
	cookie.SameSite = http.SameSiteStrictMode
	cookie.Path = "/auth"
	cookie.Expires = time.Now().Add(7 * 24 * time.Hour)

	c.SetCookie(cookie)
}

func setAccessTokenCookie(c echo.Context, accessToken string) {
	cookie := new(http.Cookie)

	cookie.Name = "access_token"
	cookie.Value = accessToken
	cookie.Path = "/"
	cookie.HttpOnly = true
	cookie.Secure = false
	cookie.SameSite = http.SameSiteStrictMode
	cookie.MaxAge = 1800

	c.SetCookie(cookie)
}

func deleteCookie(c echo.Context, name string) {
	cookie := new(http.Cookie)

	cookie.Name = name
	cookie.Value = ""
	cookie.Path = "/"
	cookie.Expires = time.Unix(0, 0)

	c.SetCookie(cookie)
}

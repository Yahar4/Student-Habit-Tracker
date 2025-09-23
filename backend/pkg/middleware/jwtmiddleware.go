package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func RequireToken(secret []byte) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			var tokenString string
			cookie, err := c.Cookie("access_token")
			if err == nil {
				tokenString = cookie.Value
			} else {
				authHeader := c.Request().Header.Get("Authorization")
				if authHeader == "" {
					return c.JSON(http.StatusUnauthorized, map[string]string{"error": "missing credentials"})
				}
				tokenString = strings.TrimPrefix(authHeader, "Bearer ")
			}

			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok || token.Header["alg"] != "HS512" {
					return nil, echo.NewHTTPError(http.StatusUnauthorized, "invalid signing method")
				}
				return secret, nil
			})

			if err != nil || !token.Valid {
				time.Sleep(100 * time.Millisecond)
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid token"})
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid claims"})
			}

			exp, ok := claims["exp"].(float64)
			if !ok {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid exp"})
			}
			if time.Now().After(time.Unix(int64(exp), 0)) {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "token expired"})
			}

			subStr, ok := claims["sub"].(string)
			if !ok {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid subject"})
			}

			userID, err := uuid.Parse(subStr)
			if err != nil {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid user id format"})
			}

			c.Set("user_id", userID)
			c.Set("user_claims", claims)

			return next(c)
		}
	}
}

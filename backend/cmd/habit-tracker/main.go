package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/SHT/cmd/httpserver"
	"github.com/SHT/pkg/database"
	"github.com/SHT/pkg/logger"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	_ "github.com/SHT/docs"
	echoSwagger "github.com/swaggo/echo-swagger"
)

// @title SHT API
// @version 1.0
// @description API для проекта SHT

// @contact.name API Support
// @contact.email support@sht.ru

// @host localhost:8080
// @BasePath /api/v1

// @description JWT Token (формат: "Bearer {token}")
func main() {
	// имплементация логера
	l := logger.CreateLogger()

	// красивый логгер
	sugar := l.Sugar()
	defer sugar.Sync()

	// подключение к базе данных
	db, err := database.ConnectDB(sugar)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	s := httpserver.NewServer(":8080", db)

	e := echo.New()

	e.GET("/swagger/*", echoSwagger.WrapHandler)

	// корс для фронтенда
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{http.MethodGet, http.MethodHead, http.MethodPut, http.MethodPatch, http.MethodPost, http.MethodDelete},
		AllowHeaders:     []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization, echo.HeaderContentType},
		AllowCredentials: true,
		MaxAge:           86400,
	}))

	// graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// запуск сервера
	go func() {
		if err := s.Run(e, sugar, db); err != nil {
			log.Fatal(err)
		}
	}()

	sugar.Infof("Server is succesfully running on port  %s", s.Address)

	<-quit
	sugar.Info("Server is shutting down...")
}

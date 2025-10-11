package httpserver

import (
	"time"

	"github.com/SHT/internal/entities/envs"
	"github.com/SHT/internal/handlers"
	"github.com/SHT/internal/repository/habits/postgres_habits"
	"github.com/SHT/internal/repository/user/postgres_user"
	"github.com/SHT/internal/routes"
	"github.com/SHT/internal/service"
	"github.com/SHT/pkg/auth"
	"github.com/labstack/echo/v4"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

type Server struct {
	Address string
	DB      *sqlx.DB
}

func NewServer(addr string, database *sqlx.DB) *Server {
	return &Server{
		Address: addr,
		DB:      database,
	}
}

func (s *Server) Run(e *echo.Echo, sugar *zap.SugaredLogger, database *sqlx.DB) error {
	api := e.Group("/api/v1")

	jwt := auth.NewJWTGenerator([]byte(envs.JWTSecret), []byte(envs.RefreshSecret), 15*time.Minute, 7*24*time.Hour)

	userRepo := postgres_user.NewUserRepoPostgres(database)
	userService := service.NewUserService(userRepo, sugar, jwt)
	userHandler := handlers.NewUserHandler(userService, sugar)

	habitRepo := postgres_habits.NewHabitRepoPostgres(database)
	habitService := service.NewHabitService(habitRepo, sugar)
	habitHandler := handlers.NewHabitHandler(habitService, sugar)

	routes.RegisterRoutes(api, userHandler, habitHandler)

	e.Logger.Fatal(e.Start(s.Address))

	return nil
}

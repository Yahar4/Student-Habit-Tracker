package httpserver

import (
	"github.com/SHT/internal/handlers"
	"github.com/SHT/internal/repository/user/postgres_user"
	"github.com/SHT/internal/routes"
	"github.com/SHT/internal/service"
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

	userRepo := postgres_user.NewUserRepoPostgres(database)
	userService := service.NewUserService(userRepo, sugar)
	userHandler := handlers.NewUserHandler(userService, sugar)

	routes.RegisterRoutes(api, userHandler)

	e.Logger.Fatal(e.Start(s.Address))

	return nil
}

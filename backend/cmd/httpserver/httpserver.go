package httpserver

import (
	"github.com/SHT/internal/routes"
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

	routes.RegisterRoutes(api)

	e.Logger.Fatal(e.Start(s.Address))

	return nil
}

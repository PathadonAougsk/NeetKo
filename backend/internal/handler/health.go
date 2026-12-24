package handler

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"github.com/hellofresh/health-go/v5"
)

type healthHandler struct {
	db *sql.DB
}

func NewHealthHandler(db *sql.DB) *healthHandler {
	return &healthHandler{db: db}
}

func (hd *healthHandler) HealthCheck() http.Handler {
	h, _ := health.New(health.WithComponent(health.Component{
		Name:    "NeetKo-backend",
		Version: "v1.0.0",
	}), health.WithChecks(health.Config{
		Name:      "Sqlite",
		Timeout:   time.Second * 3,
		SkipOnErr: false,
		Check: func(ctx context.Context) error {
			return hd.db.PingContext(ctx)
		}}))

	return h.Handler()
}

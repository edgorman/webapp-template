package service

import (
	"net/http"
	"time"

	"github.com/edgorman/webapp-template/services/backend/internal/api"
)

func (s *Service) GetHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, api.HealthResponse{
		Status:      "ok",
		Timestamp:   time.Now().UTC().Truncate(time.Second),
		Environment: s.cfg.Environment,
		Commit:      s.cfg.Commit,
	})
}

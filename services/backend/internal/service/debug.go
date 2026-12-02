package service

import (
	"net/http"
	"time"

	"github.com/edgorman/webapp-template/services/backend/internal/api"
)

func (s *Service) GetHealth(w http.ResponseWriter, _ *http.Request) { s.debug(w) }

func (s *Service) GetDebug(w http.ResponseWriter, _ *http.Request) { s.debug(w) }

func (s *Service) debug(w http.ResponseWriter) {
	writeJSON(w, http.StatusOK, api.DebugResponse{
		Status:      "ok",
		Timestamp:   time.Now().UTC().Truncate(time.Second),
		Environment: s.cfg.Environment,
		Commit:      s.cfg.Commit,
	})
}

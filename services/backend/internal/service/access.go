package service

import (
	"net/http"

	"github.com/edgorman/webapp-template/services/backend/internal/entity"
)

func requirePermission(w http.ResponseWriter, r *http.Request, permission entity.Permission) bool {
	if permission.Allows(uidFromContext(r.Context())) {
		return true
	}

	writeError(w, http.StatusForbidden, "forbidden")
	return false
}

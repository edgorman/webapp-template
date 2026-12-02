package service

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/edgorman/webapp-template/services/backend/internal/api"
	"github.com/edgorman/webapp-template/services/backend/internal/entity"
	"github.com/edgorman/webapp-template/services/backend/internal/repository"
)

const usernameAttempts = 5

func applyUpdate(req api.UpdateCurrentUserRequest, user *entity.User) error {
	candidate := *user
	if req.Username != nil {
		if err := candidate.SetUsername(*req.Username); err != nil {
			return err
		}
	}
	bio := ""
	if req.Bio != nil {
		bio = *req.Bio
	}
	if err := candidate.SetBio(bio); err != nil {
		return err
	}

	*user = candidate
	return nil
}

func userResponse(user entity.User) api.User {
	return api.User{
		Username:  user.Username,
		Bio:       user.Bio,
		CreatedAt: user.CreatedAt.UTC(),
		UpdatedAt: user.UpdatedAt.UTC(),
	}
}

func currentUserResponse(user entity.User) api.CurrentUser {
	return api.CurrentUser{
		Id:        user.ID,
		Username:  user.Username,
		Bio:       user.Bio,
		CreatedAt: user.CreatedAt.UTC(),
		UpdatedAt: user.UpdatedAt.UTC(),
	}
}

func (s *Service) GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	user, err := s.users.Get(r.Context(), uidFromContext(r.Context()))
	if errors.Is(err, repository.ErrNotFound) {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, currentUserResponse(user))
}

func (s *Service) GetUser(w http.ResponseWriter, r *http.Request, username string) {
	var candidate entity.User
	if err := candidate.SetUsername(username); err != nil {
		writeValidationError(w, err)
		return
	}

	user, err := s.users.GetByUsername(r.Context(), candidate.Username)
	if errors.Is(err, repository.ErrNotFound) {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, userResponse(user))
}

func (s *Service) saveUser(ctx context.Context, user entity.User) (entity.User, error) {
	if user.Username != "" {
		return s.users.Put(ctx, user)
	}

	var err error
	for range usernameAttempts {
		user.Username = entity.NewUsername()

		var saved entity.User
		if saved, err = s.users.Put(ctx, user); !errors.Is(err, repository.ErrUsernameTaken) {
			return saved, err
		}
	}
	return entity.User{}, fmt.Errorf("no free username after %d attempts: %v", usernameAttempts, err)
}

func (s *Service) PutUser(w http.ResponseWriter, r *http.Request) {
	id := uidFromContext(r.Context())

	var body api.UpdateCurrentUserRequest
	if !readJSON(w, r, &body) {
		return
	}

	user, err := s.users.Get(r.Context(), id)
	created := errors.Is(err, repository.ErrNotFound)
	if err != nil && !created {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	user.ID = id

	if err := applyUpdate(body, &user); err != nil {
		writeValidationError(w, err)
		return
	}

	saved, err := s.saveUser(r.Context(), user)
	if errors.Is(err, repository.ErrUsernameTaken) {
		writeError(w, http.StatusConflict, "username already taken")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, currentUserResponse(saved))
}

func (s *Service) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id := uidFromContext(r.Context())

	if _, err := s.users.Get(r.Context(), id); errors.Is(err, repository.ErrNotFound) {
		writeError(w, http.StatusNotFound, "user not found")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	if err := s.notes.DeleteOwned(r.Context(), id); err != nil {
		s.logger().Error("erasing account content failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if err := s.users.Delete(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

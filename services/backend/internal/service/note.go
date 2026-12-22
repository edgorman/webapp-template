package service

import (
	"errors"
	"net/http"

	"github.com/edgorman/webapp-template/services/backend/internal/api"
	"github.com/edgorman/webapp-template/services/backend/internal/entity"
	"github.com/edgorman/webapp-template/services/backend/internal/repository"
)

func noteResponse(x entity.Note, author string) api.Note {
	return api.Note{
		Id:             x.ID,
		AuthorUsername: author,
		Title:          x.Title,
		Body:           x.Body,
		Visibility:     api.Visibility(x.Visibility),
		CreatedAt:      x.CreatedAt.UTC(),
		UpdatedAt:      x.UpdatedAt.UTC(),
	}
}

func (s *Service) writeNote(w http.ResponseWriter, r *http.Request, status int, x entity.Note) {
	authors, err := s.usernamesFor(r.Context(), []string{x.OwnerID})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, status, noteResponse(x, authors[x.OwnerID]))
}

func decodeNoteRequest(w http.ResponseWriter, r *http.Request, x *entity.Note) bool {
	var body api.NoteRequest
	if !readJSON(w, r, &body) {
		return false
	}

	candidate := *x
	for _, set := range []func() error{
		func() error { return candidate.SetTitle(body.Title) },
		func() error { return candidate.SetBody(body.Body) },
		func() error { return candidate.SetVisibility(entity.Visibility(body.Visibility)) },
	} {
		if err := set(); err != nil {
			writeValidationError(w, err)
			return false
		}
	}
	*x = candidate
	return true
}

func (s *Service) requireNotePermission(w http.ResponseWriter, r *http.Request, id string, action entity.Action) (entity.Note, bool) {
	x, err := s.resources.Notes.Get(r.Context(), id)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		writeError(w, http.StatusInternalServerError, "internal error")
		return entity.Note{}, false
	}

	// What the caller can't read is a 404, so a refusal doesn't confirm it exists.
	uid := uidFromContext(r.Context())
	if err != nil || !x.Permission(entity.ActionRead).Allows(uid) {
		writeError(w, http.StatusNotFound, "note not found")
		return entity.Note{}, false
	}
	if !x.Permission(action).Allows(uid) {
		writeError(w, http.StatusForbidden, "forbidden")
		return entity.Note{}, false
	}
	return x, true
}

func (s *Service) ListNotes(w http.ResponseWriter, r *http.Request, query api.ListNotesParams) {
	params, err := listParams(query.Limit, query.StartAfter, query.StartAfterId)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	found, hasMore, err := s.resources.Notes.List(r.Context(), uidFromContext(r.Context()), params)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	uids := make([]string, 0, len(found))
	for _, x := range found {
		uids = append(uids, x.OwnerID)
	}
	authors, err := s.usernamesFor(r.Context(), uids)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	page := api.NotePage{Notes: make([]api.Note, 0, len(found)), HasMore: hasMore}
	for _, x := range found {
		page.Notes = append(page.Notes, noteResponse(x, authors[x.OwnerID]))
	}
	writeJSON(w, http.StatusOK, page)
}

func (s *Service) GetNote(w http.ResponseWriter, r *http.Request, id string) {
	x, ok := s.requireNotePermission(w, r, id, entity.ActionRead)
	if !ok {
		return
	}
	s.writeNote(w, r, http.StatusOK, x)
}

func (s *Service) CreateNote(w http.ResponseWriter, r *http.Request) {
	x := entity.Note{OwnerID: uidFromContext(r.Context())}
	if !requirePermission(w, r, x.Permission(entity.ActionCreate)) {
		return
	}
	if !decodeNoteRequest(w, r, &x) {
		return
	}

	created, err := s.resources.Notes.Create(r.Context(), x)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	s.writeNote(w, r, http.StatusCreated, created)
}

func (s *Service) UpdateNote(w http.ResponseWriter, r *http.Request, id string) {
	x, ok := s.requireNotePermission(w, r, id, entity.ActionUpdate)
	if !ok {
		return
	}
	if !decodeNoteRequest(w, r, &x) {
		return
	}

	updated, err := s.resources.Notes.Update(r.Context(), x)
	if errors.Is(err, repository.ErrNotFound) {
		writeError(w, http.StatusNotFound, "note not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	s.writeNote(w, r, http.StatusOK, updated)
}

func (s *Service) DeleteNote(w http.ResponseWriter, r *http.Request, id string) {
	x, ok := s.requireNotePermission(w, r, id, entity.ActionDelete)
	if !ok {
		return
	}

	if err := s.resources.Notes.Delete(r.Context(), x.ID); err != nil && !errors.Is(err, repository.ErrNotFound) {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

package service

import (
	"context"
	"errors"
	"net/http"

	"github.com/edgorman/webapp-template/services/backend/internal/api"
	"github.com/edgorman/webapp-template/services/backend/internal/entity"
	"github.com/edgorman/webapp-template/services/backend/internal/repository"
)

func noteResponse(note entity.Note, author string) api.Note {
	return api.Note{
		Id:             note.ID,
		AuthorUsername: author,
		Title:          note.Title,
		Body:           note.Body,
		Visibility:     api.Visibility(note.Visibility),
		CreatedAt:      note.CreatedAt.UTC(),
		UpdatedAt:      note.UpdatedAt.UTC(),
	}
}

func (s *Service) usernamesFor(ctx context.Context, uids []string) (map[string]string, error) {
	usernames := make(map[string]string)
	for _, uid := range uids {
		if _, resolved := usernames[uid]; resolved {
			continue
		}

		user, err := s.users.Get(ctx, uid)
		if errors.Is(err, repository.ErrNotFound) {
			usernames[uid] = ""
			continue
		}
		if err != nil {
			return nil, err
		}
		usernames[uid] = user.Username
	}
	return usernames, nil
}

func (s *Service) writeNote(w http.ResponseWriter, r *http.Request, status int, note entity.Note) {
	authors, err := s.usernamesFor(r.Context(), []string{note.OwnerID})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, status, noteResponse(note, authors[note.OwnerID]))
}

func decodeNoteRequest(w http.ResponseWriter, r *http.Request, note *entity.Note) bool {
	var body api.NoteRequest
	if !readJSON(w, r, &body) {
		return false
	}

	candidate := *note
	err := candidate.SetTitle(body.Title)
	if err == nil {
		err = candidate.SetBody(body.Body)
	}
	if err == nil {
		err = candidate.SetVisibility(entity.Visibility(body.Visibility))
	}
	if err != nil {
		writeValidationError(w, err)
		return false
	}

	*note = candidate
	return true
}

func (s *Service) requireNotePermission(w http.ResponseWriter, r *http.Request, id string, action entity.Action) (entity.Note, bool) {
	note, err := s.notes.Get(r.Context(), id)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		writeError(w, http.StatusInternalServerError, "internal error")
		return entity.Note{}, false
	}

	// A note the caller can't read is a 404, so a refusal doesn't confirm it exists.
	uid := uidFromContext(r.Context())
	if err != nil || !note.Permission(entity.ActionRead).Allows(uid) {
		writeError(w, http.StatusNotFound, "note not found")
		return entity.Note{}, false
	}
	if !note.Permission(action).Allows(uid) {
		writeError(w, http.StatusForbidden, "forbidden")
		return entity.Note{}, false
	}
	return note, true
}

const listNotesDefaultLimit = 20

func listParams(query api.ListNotesParams) (repository.ListParams, error) {
	params := repository.ListParams{Limit: listNotesDefaultLimit}

	if query.Limit != nil {
		if *query.Limit <= 0 {
			return repository.ListParams{}, errors.New("limit must be a positive integer")
		}
		params.Limit = *query.Limit
	}
	if query.StartAfter != nil {
		params.StartAfter = *query.StartAfter
	}

	return params, nil
}

func (s *Service) ListNotes(w http.ResponseWriter, r *http.Request, query api.ListNotesParams) {
	params, err := listParams(query)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	notes, hasMore, err := s.notes.List(r.Context(), uidFromContext(r.Context()), params)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	uids := make([]string, 0, len(notes))
	for _, note := range notes {
		uids = append(uids, note.OwnerID)
	}
	authors, err := s.usernamesFor(r.Context(), uids)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	page := api.NotePage{Notes: make([]api.Note, 0, len(notes)), HasMore: hasMore}
	for _, note := range notes {
		page.Notes = append(page.Notes, noteResponse(note, authors[note.OwnerID]))
	}
	writeJSON(w, http.StatusOK, page)
}

func (s *Service) GetNote(w http.ResponseWriter, r *http.Request, id string) {
	note, ok := s.requireNotePermission(w, r, id, entity.ActionRead)
	if !ok {
		return
	}
	s.writeNote(w, r, http.StatusOK, note)
}

func (s *Service) CreateNote(w http.ResponseWriter, r *http.Request) {
	note := entity.Note{OwnerID: uidFromContext(r.Context())}
	if !requirePermission(w, r, note.Permission(entity.ActionCreate)) {
		return
	}
	if !decodeNoteRequest(w, r, &note) {
		return
	}

	created, err := s.notes.Create(r.Context(), note)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	s.writeNote(w, r, http.StatusCreated, created)
}

func (s *Service) UpdateNote(w http.ResponseWriter, r *http.Request, id string) {
	note, ok := s.requireNotePermission(w, r, id, entity.ActionUpdate)
	if !ok {
		return
	}
	if !decodeNoteRequest(w, r, &note) {
		return
	}

	updated, err := s.notes.Update(r.Context(), note)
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
	note, ok := s.requireNotePermission(w, r, id, entity.ActionDelete)
	if !ok {
		return
	}

	if err := s.notes.Delete(r.Context(), note.ID); err != nil && !errors.Is(err, repository.ErrNotFound) {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

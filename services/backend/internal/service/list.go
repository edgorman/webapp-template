package service

import (
	"context"
	"errors"
	"time"

	"github.com/edgorman/webapp-template/services/backend/internal/repository"
)

const listDefaultLimit = 20

func listParams(limit *int, startAfter *time.Time, startAfterID *string) (repository.ListParams, error) {
	params := repository.ListParams{Limit: listDefaultLimit}
	if limit != nil {
		if *limit <= 0 {
			return repository.ListParams{}, errors.New("limit must be a positive integer")
		}
		params.Limit = *limit
	}
	if startAfter != nil {
		params.StartAfter = *startAfter
		if startAfterID != nil {
			params.StartAfterID = *startAfterID
		}
	}
	return params, nil
}

// usernamesFor resolves owners' usernames in one batched read.
func (s *Service) usernamesFor(ctx context.Context, uids []string) (map[string]string, error) {
	users, err := s.users.GetMany(ctx, uids)
	if err != nil {
		return nil, err
	}
	usernames := make(map[string]string, len(users))
	for uid, user := range users {
		usernames[uid] = user.Username
	}
	return usernames, nil
}

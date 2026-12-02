package repository

import "errors"

var ErrNotFound = errors.New("not found")

var ErrUsernameTaken = errors.New("username taken")

var ErrAuthNotConfigured = errors.New("authentication is not configured")

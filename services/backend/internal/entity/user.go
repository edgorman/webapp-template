package entity

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	MinUsernameLength = 3
	MaxUsernameLength = 30
	MaxBioLength      = 500
)

var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9-]+$`)

var reservedUsernames = map[string]bool{"me": true}

type User struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Bio       string    `json:"bio,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (u User) Permission(action Action) Permission {
	permission := PermissionFor(ResourceUser, action)
	permission.OwnerID = u.ID
	return permission
}

func (u *User) SetUsername(username string) error {
	trimmed := strings.TrimSpace(username)
	switch {
	case trimmed == "":
		return ValidationError{Field: "username", Message: "is required"}
	case !usernamePattern.MatchString(trimmed):
		return ValidationError{Field: "username", Message: "must contain only letters, digits, and hyphens"}
	case reservedUsernames[strings.ToLower(trimmed)]:
		return ValidationError{Field: "username", Message: "is reserved"}
	case len(trimmed) < MinUsernameLength:
		return ValidationError{Field: "username", Message: minLengthMessage(MinUsernameLength)}
	case len(trimmed) > MaxUsernameLength:
		return ValidationError{Field: "username", Message: lengthMessage(MaxUsernameLength)}
	}

	u.Username = trimmed
	return nil
}

func (u User) UsernameKey() string {
	return strings.ToLower(u.Username)
}

func (u *User) SetBio(bio string) error {
	trimmed := strings.TrimSpace(bio)
	if utf8.RuneCountInString(trimmed) > MaxBioLength {
		return ValidationError{Field: "bio", Message: lengthMessage(MaxBioLength)}
	}

	u.Bio = trimmed
	return nil
}

func (u User) Normalized() (User, error) {
	if u.ID == "" {
		return User{}, ValidationError{Field: "id", Message: "is required"}
	}

	candidate := u
	if err := candidate.SetUsername(u.Username); err != nil {
		return User{}, err
	}
	if err := candidate.SetBio(u.Bio); err != nil {
		return User{}, err
	}
	return candidate, nil
}

func (u User) Validate() error {
	_, err := u.Normalized()
	return err
}

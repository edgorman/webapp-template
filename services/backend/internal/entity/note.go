package entity

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	MaxTitleLength = 200
	MaxBodyLength  = 100_000
)

type Visibility string

const (
	VisibilityPublic  Visibility = "public"
	VisibilityPrivate Visibility = "private"
)

func (v Visibility) Valid() bool {
	return v == VisibilityPublic || v == VisibilityPrivate
}

type Note struct {
	ID         string
	OwnerID    string
	Title      string
	Body       string
	Visibility Visibility
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (n *Note) SetTitle(title string) error {
	trimmed := strings.TrimSpace(title)
	if utf8.RuneCountInString(trimmed) > MaxTitleLength {
		return ValidationError{Field: "title", Message: lengthMessage(MaxTitleLength)}
	}

	n.Title = trimmed
	return nil
}

func (n *Note) SetBody(body string) error {
	if utf8.RuneCountInString(body) > MaxBodyLength {
		return ValidationError{Field: "body", Message: lengthMessage(MaxBodyLength)}
	}

	n.Body = body
	return nil
}

func (n *Note) SetVisibility(visibility Visibility) error {
	if !visibility.Valid() {
		return ValidationError{
			Field:   "visibility",
			Message: fmt.Sprintf("must be %q or %q", VisibilityPublic, VisibilityPrivate),
		}
	}

	n.Visibility = visibility
	return nil
}

func (n Note) Validate() error {
	if n.OwnerID == "" {
		return ValidationError{Field: "ownerId", Message: "is required"}
	}

	candidate := n
	if err := candidate.SetTitle(n.Title); err != nil {
		return err
	}
	if err := candidate.SetBody(n.Body); err != nil {
		return err
	}
	return candidate.SetVisibility(n.Visibility)
}

func (n Note) IsOwnedBy(uid string) bool {
	return n.OwnerID != "" && n.OwnerID == uid
}

func (n Note) Permission(action Action) Permission {
	permission := PermissionFor(ResourceNote, action)
	permission.OwnerID = n.OwnerID
	if action == ActionRead && n.Visibility != VisibilityPublic {
		permission.Access = AccessPrivate
	}
	return permission
}

func (n Note) CanBeReadBy(uid string) bool {
	return n.Permission(ActionRead).Allows(uid)
}

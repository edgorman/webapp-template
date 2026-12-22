package entity

import (
	"strings"
	"time"
	"unicode/utf8"
)

type Visibility string

const (
	VisibilityPublic  Visibility = "public"
	VisibilityPrivate Visibility = "private"
)

func (v Visibility) Valid() bool {
	switch v {
	case VisibilityPublic, VisibilityPrivate:
		return true
	}
	return false
}

const (
	NoteTitleMaxLength = 200
	NoteBodyMaxLength  = 100000
)

type Note struct {
	ID         string
	OwnerID    string
	Title      string
	Body       string
	Visibility Visibility
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (x *Note) SetTitle(value string) error {
	value = strings.TrimSpace(value)
	if utf8.RuneCountInString(value) > NoteTitleMaxLength {
		return ValidationError{Field: "title", Message: lengthMessage(NoteTitleMaxLength)}
	}
	x.Title = value
	return nil
}

func (x *Note) SetBody(value string) error {
	if utf8.RuneCountInString(value) > NoteBodyMaxLength {
		return ValidationError{Field: "body", Message: lengthMessage(NoteBodyMaxLength)}
	}
	x.Body = value
	return nil
}

func (x *Note) SetVisibility(value Visibility) error {
	if !value.Valid() {
		return ValidationError{Field: "visibility", Message: "must be \"public\" or \"private\""}
	}
	x.Visibility = value
	return nil
}

func (x Note) Validate() error {
	if x.OwnerID == "" {
		return ValidationError{Field: "ownerId", Message: "is required"}
	}
	candidate := x
	if err := candidate.SetTitle(x.Title); err != nil {
		return err
	}
	if err := candidate.SetBody(x.Body); err != nil {
		return err
	}
	if err := candidate.SetVisibility(x.Visibility); err != nil {
		return err
	}
	return nil
}

func (x Note) Permission(action Action) Permission {
	permission := PermissionFor(ResourceNote, action)
	permission.OwnerID = x.OwnerID
	if action == ActionRead && x.Visibility != VisibilityPublic {
		permission.Access = AccessOwner
	}
	return permission
}

func (x Note) CanBeReadBy(uid string) bool {
	return x.Permission(ActionRead).Allows(uid)
}

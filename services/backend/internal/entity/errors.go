package entity

import "fmt"

type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("%s %s", e.Field, e.Message)
}

func lengthMessage(max int) string {
	return fmt.Sprintf("must be %d characters or fewer", max)
}

func minLengthMessage(min int) string {
	return fmt.Sprintf("must be %d characters or more", min)
}

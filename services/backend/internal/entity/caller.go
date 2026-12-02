package entity

import "time"

type Caller struct {
	UID string
	// ExpiresAt is when the credential stops being valid, and so when a session holding it ends.
	ExpiresAt time.Time
}

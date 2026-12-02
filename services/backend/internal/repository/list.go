package repository

import "time"

type ListParams struct {
	Limit        int
	StartAfter   time.Time
	StartAfterID string
}

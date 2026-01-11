package domain

import (
	"time"
)

type Article struct {
	ID        string
	Title     string
	CreatedAt time.Time
}

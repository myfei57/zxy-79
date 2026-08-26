package store

import (
	"time"

	"github.com/google/uuid"
)

func NewID() string {
	return uuid.NewString()
}

func NowStamp() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}

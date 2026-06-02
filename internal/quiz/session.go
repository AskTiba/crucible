package quiz

import (
	"time"

	"github.com/google/uuid"
)

func newID() string {
	return uuid.New().String()
}

func timestamp() string {
	return time.Now().UTC().Format(time.RFC3339)
}

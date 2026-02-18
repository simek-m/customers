package types

import (
	"time"

	"github.com/google/uuid"
)

type Customer struct {
	ExternalID  uuid.UUID
	Name        string
	Email       string
	DateOfBirth time.Time
}

package model

import (
	"time"

	"github.com/google/uuid"
)

type Customer struct {
	ExternalID  uuid.UUID `gorm:"type:char(36);primaryKey;column:external_id"`
	Name        string    `gorm:"type:varchar(255);not null;column:name"`
	Email       string    `gorm:"type:varchar(255);not null;index;column:email"`
	DateOfBirth time.Time `gorm:"type:datetime;not null;column:date_of_birth"`
	CreatedAt   time.Time `gorm:"autoCreateTime;column:created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime;column:updated_at"`
}

package models

import (
	"time"

	"github.com/google/uuid"
)

type Outbox struct {
	ID          uuid.UUID       `json:"id" gorm:"primaryKey"`
	Message     string     `json:"message"`
	CreatedAt   time.Time  `json:"created_at"`
	ProcessedAt *time.Time `json:"processed_at"`
}
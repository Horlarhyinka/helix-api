package models

import "time"

type Outbox struct {
	Base
	Identifier      string `gorm:"not null;unique"`
	Handler         string `gorm:"not null"`
	FailedCount     int32
	LastError       *string
	LastProcessedAt *time.Time
	Status          string `gorm:"not null;default:QUEUED"`
	Data            string `gorm:"type:jsonb;serializer:json"`
	Prioritize      bool
}

const (
	OutboxStatusQueued    = "QUEUED"
	OutboxStatusFailed    = "FAILED"
	OutboxStatusProcessed = "PROCESSED"
)

func (Outbox) TableName() string {
	return "outbox"
}

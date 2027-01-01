package models

import (
	"time"

	"github.com/google/uuid"
)

type BoardColumn struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	// Preserve automation targets when their original column is removed.
	Routes []string `json:"routes,omitempty"`
}

type CardDetails struct {
	Notes   string      `json:"notes,omitempty"`
	Labels  []string    `json:"labels,omitempty"`
	Members []uuid.UUID `json:"members,omitempty"`
	Teams   []uuid.UUID `json:"teams,omitempty"`
}

type Board struct {
	Columns []BoardColumn `gorm:"serializer:json;type:jsonb" json:"columns,omitempty"`
	TeamIDs []uuid.UUID   `gorm:"serializer:json;type:jsonb" json:"-"`
	BaseModel
	OrganizationID uuid.UUID `gorm:"type:uuid;not null;index" json:"organization_id"`
	OwnerID        uuid.UUID `gorm:"type:uuid;not null;index" json:"owner_id"`
	Name           string    `gorm:"size:90;not null" json:"name"`
}

// A null user grants the workspace access. Grants never confer chat rights.
type BoardShare struct {
	BaseModel
	BoardID        uuid.UUID  `gorm:"type:uuid;not null;index" json:"board_id"`
	OrganizationID uuid.UUID  `gorm:"type:uuid;not null;index" json:"organization_id"`
	UserID         *uuid.UUID `gorm:"type:uuid" json:"user_id"`
	Label          string     `json:"label"`
}

type BoardCard struct {
	BaseModel
	BoardID        uuid.UUID   `gorm:"type:uuid;not null;uniqueIndex:idx_board_customer" json:"board_id"`
	ContactID      *uuid.UUID  `gorm:"type:uuid;uniqueIndex:idx_board_customer" json:"contact_id"`
	OrganizationID uuid.UUID   `gorm:"type:uuid;not null;index" json:"organization_id"`
	Stage          string      `gorm:"size:24;not null" json:"stage"`
	Title          string      `gorm:"size:512" json:"title"`
	Details        CardDetails `gorm:"serializer:json;type:jsonb" json:"details"`
	Position       int         `gorm:"default:0" json:"position"`
	DueAt          *time.Time  `json:"due_at"`
}

// A slot is an agent's availability. A reservation converts that exact row
// to a booking. Only new availability is free to book.
type Appointment struct {
	BaseModel
	OrganizationID uuid.UUID  `gorm:"type:uuid;not null;index" json:"organization_id"`
	AgentID        uuid.UUID  `gorm:"type:uuid;not null;index:idx_agent_start" json:"agent_id"`
	StartsAt       time.Time  `gorm:"not null;index:idx_agent_start" json:"starts_at"`
	EndsAt         time.Time  `gorm:"not null" json:"ends_at"`
	Zone           string     `gorm:"size:80" json:"zone"`
	Status         string     `gorm:"size:20;not null" json:"status"`
	BoardID        *uuid.UUID `gorm:"type:uuid;index" json:"board_id,omitempty"`
	ContactID      *uuid.UUID `gorm:"type:uuid;index" json:"contact_id,omitempty"`
	BookedBy       *uuid.UUID `gorm:"type:uuid" json:"booked_by,omitempty"`
	Notification   string     `gorm:"size:24;index" json:"notification,omitempty"`
	Failure        string     `json:"failure,omitempty"`
	MessageID      *uuid.UUID `gorm:"type:uuid;index" json:"message_id,omitempty"`
}

package model

import "time"

type Report struct {
	ID                int        `json:"id"`
	UserID            *int       `json:"user_id"`
	CategoryID        *int       `json:"category_id"`
	AgencyID          *int       `json:"agency_id"`
	OfficerID         *int       `json:"officer_id"`
	Reference         string     `json:"reference"`
	Title             string     `json:"title"`
	Description       string     `json:"description"`
	District          *string    `json:"district"`
	Place             *string    `json:"place"`
	Address           *string    `json:"address"`
	Coordinates       *string    `json:"coordinates"`
	Anonymous         bool       `json:"anonymous"`
	NotificationEmail bool       `json:"notification_email"`
	NotificationSMS   bool       `json:"notification_sms"`
	Status            string     `json:"status"`
	Priority          *string    `json:"priority"`
	SLAHours          *int       `json:"sla_hours"`
	DueAt             *time.Time `json:"due_at"`
	RejectionReason   *string    `json:"rejection_reason"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

const (
	StatusSubmitted        = "Submitted"
	StatusReceived         = "Received"
	StatusInReview         = "In review"
	StatusAssigned         = "Assigned"
	StatusAwaitingYourInfo = "Awaiting your info"
	StatusResolved         = "Resolved"
	StatusClosed           = "Closed"
)

const (
	PriorityLow    = "Low"
	PriorityMedium = "Medium"
	PriorityHigh   = "High"
	PriorityUrgent = "Urgent"
)

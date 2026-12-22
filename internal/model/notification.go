package model

import "time"

type Notification struct {
	ID          int       `json:"id"`
	RecipientID *int      `json:"recipient_id"`
	ReportID    *int      `json:"report_id"`
	Type        *string   `json:"type"`
	IsRead      bool      `json:"is_read"`
	CreatedAt   time.Time `json:"created_at"`
}

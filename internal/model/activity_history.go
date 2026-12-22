package model

import "time"

type ActivityHistory struct {
	ID           int       `json:"id"`
	ReportID     *int      `json:"report_id"`
	ActorID      *int      `json:"actor_id"`
	StatusBefore *string   `json:"status_before"`
	StatusAfter  *string   `json:"status_after"`
	Note         *string   `json:"note"`
	CreatedAt    time.Time `json:"created_at"`
}

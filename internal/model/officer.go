package model

import "time"

type Officer struct {
	ID           int       `json:"id"`
	CredentialID int       `json:"credential_id"`
	AgencyID     *int      `json:"agency_id"`
	Name         string    `json:"name"`
	BadgeNumber  string    `json:"badge_number"`
	Division     *string   `json:"division"`
	Status       bool      `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

package model

import "time"

type Category struct {
	ID          int       `json:"id"`
	AgencyID    *int      `json:"agency_id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

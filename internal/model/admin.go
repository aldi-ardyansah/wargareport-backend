package model

import "time"

type Admin struct {
	ID           int       `json:"id"`
	CredentialID int       `json:"credential_id"`
	Name         string    `json:"name"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

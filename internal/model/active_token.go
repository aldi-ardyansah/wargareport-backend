package model

import "time"

type ActiveToken struct {
	ID           int64     `json:"id"`
	Token        string    `json:"-"`
	CredentialID int       `json:"credential_id"`
	ExpiresAt    time.Time `json:"expires_at"`
	CreatedAt    time.Time `json:"created_at"`
}

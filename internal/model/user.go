package model

import "time"

type User struct {
	ID           int       `json:"id"`
	CredentialID int       `json:"credential_id"`
	Name         string    `json:"name"`
	Phone        *string   `json:"phone"`
	NIK          *string   `json:"nik"`
	ProfileImage *string   `json:"profile_image"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

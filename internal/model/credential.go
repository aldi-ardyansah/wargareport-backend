package model

import "time"

type Credential struct {
	ID        int       `json:"id"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

const (
	RoleUser    = "user"
	RoleAdmin   = "admin"
	RoleOfficer = "officer"
)

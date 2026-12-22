package model

import "time"

type UserSetting struct {
	ID                         int       `json:"id"`
	UserID                     int       `json:"user_id"`
	EmailStatusTransitions     bool      `json:"email_status_transitions"`
	UrgentSMSAlerts            bool      `json:"urgent_sms_alerts"`
	WeeklyWardResolutionDigest bool      `json:"weekly_ward_resolution_digest"`
	CreatedAt                  time.Time `json:"created_at"`
	UpdatedAt                  time.Time `json:"updated_at"`
}

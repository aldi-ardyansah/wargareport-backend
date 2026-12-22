package model

import "time"

type ReportUpvote struct {
	ID        int       `json:"id"`
	ReportID  *int      `json:"report_id"`
	UserID    *int      `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
}

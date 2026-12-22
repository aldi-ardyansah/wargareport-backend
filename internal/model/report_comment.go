package model

import "time"

type ReportComment struct {
	ID        int       `json:"id"`
	ReportID  *int      `json:"report_id"`
	AuthorID  *int      `json:"author_id"`
	Comment   string    `json:"comment"`
	CreatedAt time.Time `json:"created_at"`
}

package model

import "time"

type ReportAttachment struct {
	ID         int       `json:"id"`
	ReportID   *int      `json:"report_id"`
	FileName   string    `json:"file_name"`
	FileType   *string   `json:"file_type"`
	FileSize   *int      `json:"file_size"`
	FileData   *string   `json:"file_data"`
	UploadedAt time.Time `json:"uploaded_at"`
}

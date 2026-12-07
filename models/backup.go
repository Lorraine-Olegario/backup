package models

import (
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/crypt"
)

type BackupStatus string

const (
	BackupPending   BackupStatus = "pending"
	BackupRunning   BackupStatus = "running"
	BackupCompleted BackupStatus = "completed"
	BackupFailed    BackupStatus = "failed"
)

type Backup struct {
	ID          int64        `json:"id"`
	Status      BackupStatus `json:"status" db:",default"`
	FileName    *string      `json:"file_name"`
	Size        *int64       `json:"size"`
	DriveFileID *string      `json:"drive_file_id"`
	Error       *string      `json:"error"`
	FinishedAt  *time.Time   `json:"finished_at"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

type BackupSource struct {
	ID        int64     `json:"id"`
	Path      string    `json:"path"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type DriveAccount struct {
	ID        int64                          `json:"id"`
	Email     string                         `json:"email"`
	Token     *crypt.Encrypted[social.Token] `json:"-"`
	CreatedAt time.Time                      `json:"created_at"`
	UpdatedAt time.Time                      `json:"updated_at"`
}

package models

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

type TaskAttachmentKind string

const (
	TaskAttachmentKindInstruction TaskAttachmentKind = "INSTRUCTION"
	TaskAttachmentKindBefore      TaskAttachmentKind = "BEFORE"
	TaskAttachmentKindReference   TaskAttachmentKind = "REFERENCE"
)

type TaskAttachment struct {
	ID             uint64             `json:"id" gorm:"primaryKey;type:bigint"`
	TaskID         uint64             `json:"task_id" gorm:"index:idx_task_attachments_task_created,priority:1"`
	Task           *Task              `json:"task,omitempty" gorm:"foreignKey:TaskID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:CASCADE"`
	UploaderUserID uint64             `json:"uploader_user_id" gorm:"index:idx_task_attachments_uploader_created,priority:1"`
	UploaderUser   *User              `json:"uploader_user,omitempty" gorm:"foreignKey:UploaderUserID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	Kind           TaskAttachmentKind `json:"kind" gorm:"type:ENUM('INSTRUCTION','BEFORE','REFERENCE');default:'INSTRUCTION'"`
	StorageKey     string             `json:"storage_key" gorm:"size:255"`
	PublicURL      *string            `json:"public_url" gorm:"type:text;default:NULL"`
	MimeType       *string            `json:"mime_type" gorm:"size:64;default:NULL"`
	SizeBytes      *int64             `json:"size_bytes" gorm:"default:NULL"`
	Width          *int               `json:"width" gorm:"default:NULL"`
	Height         *int               `json:"height" gorm:"default:NULL"`
	CreatedAt      time.Time          `json:"created_at" gorm:"index:idx_task_attachments_task_created,priority:2;index:idx_task_attachments_uploader_created,priority:2"`
}

func (TaskAttachment) TableName() string {
	return "task_attachments"
}

func (a *TaskAttachment) BeforeSave(tx *gorm.DB) error {
	_ = tx

	switch a.Kind {
	case "", TaskAttachmentKindInstruction:
		a.Kind = TaskAttachmentKindInstruction
	case TaskAttachmentKindBefore, TaskAttachmentKindReference:
	default:
		return errors.New("invalid attachment kind")
	}

	a.StorageKey = strings.TrimSpace(a.StorageKey)
	if a.StorageKey == "" {
		return errors.New("storage_key is required")
	}

	if a.PublicURL != nil {
		u := strings.TrimSpace(*a.PublicURL)
		if u == "" {
			a.PublicURL = nil
		} else {
			a.PublicURL = &u
		}
	}

	if a.MimeType != nil {
		m := strings.TrimSpace(*a.MimeType)
		if m == "" {
			a.MimeType = nil
		} else {
			a.MimeType = &m
		}
	}

	if a.SizeBytes != nil && *a.SizeBytes < 0 {
		return errors.New("size_bytes must be >= 0")
	}
	if a.Width != nil && *a.Width < 0 {
		return errors.New("width must be >= 0")
	}
	if a.Height != nil && *a.Height < 0 {
		return errors.New("height must be >= 0")
	}
	if a.CreatedAt.IsZero() {
		a.CreatedAt = time.Now()
	}

	return nil
}

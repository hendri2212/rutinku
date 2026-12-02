package models

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

type CompletionAttachmentKind string

const (
	CompletionAttachmentKindAfter CompletionAttachmentKind = "AFTER"
	CompletionAttachmentKindProof CompletionAttachmentKind = "PROOF"
)

type CompletionAttachment struct {
	ID              uint64                   `json:"id" gorm:"primaryKey;type:bigint"`
	CompletionID    uint64                   `json:"completion_id" gorm:"index:idx_completion_attachments_completion_created,priority:1"`
	Completion      *TaskCompletion          `json:"completion,omitempty" gorm:"foreignKey:CompletionID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:CASCADE"`
	UploaderChildID uint64                   `json:"uploader_child_id" gorm:"index:idx_completion_attachments_uploader_created,priority:1"`
	UploaderChild   *User                    `json:"uploader_child,omitempty" gorm:"foreignKey:UploaderChildID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	Kind            CompletionAttachmentKind `json:"kind" gorm:"type:ENUM('AFTER','PROOF');default:'PROOF'"`
	StorageKey      string                   `json:"storage_key" gorm:"size:255"`
	PublicURL       *string                  `json:"public_url" gorm:"type:text;default:NULL"`
	MimeType        *string                  `json:"mime_type" gorm:"size:64;default:NULL"`
	SizeBytes       *int64                   `json:"size_bytes" gorm:"default:NULL"`
	Width           *int                     `json:"width" gorm:"default:NULL"`
	Height          *int                     `json:"height" gorm:"default:NULL"`
	CreatedAt       time.Time                `json:"created_at" gorm:"index:idx_completion_attachments_completion_created,priority:2;index:idx_completion_attachments_uploader_created,priority:2"`
}

func (CompletionAttachment) TableName() string {
	return "completion_attachments"
}

func (a *CompletionAttachment) BeforeSave(tx *gorm.DB) error {
	_ = tx

	switch a.Kind {
	case "", CompletionAttachmentKindProof:
		a.Kind = CompletionAttachmentKindProof
	case CompletionAttachmentKindAfter:
	default:
		return errors.New("invalid completion attachment kind")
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

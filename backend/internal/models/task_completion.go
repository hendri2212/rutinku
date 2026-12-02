package models

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

type TaskCompletionApprovalStatus string

const (
	TaskCompletionApprovalStatusPending  TaskCompletionApprovalStatus = "PENDING"
	TaskCompletionApprovalStatusApproved TaskCompletionApprovalStatus = "APPROVED"
	TaskCompletionApprovalStatusRejected TaskCompletionApprovalStatus = "REJECTED"
)

type TaskCompletion struct {
	ID                uint64                       `json:"id" gorm:"primaryKey;type:bigint"`
	FamilyID          uint64                       `json:"family_id" gorm:"index:idx_task_completions_family_child_completed,priority:1;index:idx_task_completions_family_approval_completed,priority:1"`
	Family            *Family                      `json:"family,omitempty" gorm:"foreignKey:FamilyID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	TaskInstanceID    uint64                       `json:"task_instance_id"`
	TaskInstance      *TaskInstance                `json:"task_instance,omitempty" gorm:"foreignKey:TaskInstanceID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:CASCADE"`
	ChildID           uint64                       `json:"child_id" gorm:"index:idx_task_completions_family_child_completed,priority:2"`
	Child             *User                        `json:"child,omitempty" gorm:"foreignKey:ChildID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	CompletedAt       time.Time                    `json:"completed_at" gorm:"index:idx_task_completions_family_child_completed,priority:3;index:idx_task_completions_family_approval_completed,priority:3"`
	EvidenceURL       *string                      `json:"evidence_url" gorm:"size:2048;default:NULL"`
	Note              *string                      `json:"note" gorm:"type:text;default:NULL"`
	ApprovalStatus    TaskCompletionApprovalStatus `json:"approval_status" gorm:"type:ENUM('PENDING','APPROVED','REJECTED');index:idx_task_completions_family_approval_completed,priority:2"`
	ApprovedBy        *uint64                      `json:"approved_by" gorm:"default:NULL"`
	ApprovedByUser    *User                        `json:"approved_by_user,omitempty" gorm:"foreignKey:ApprovedBy;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	ApprovedAt        *time.Time                   `json:"approved_at" gorm:"default:NULL"`
	Attachments       []CompletionAttachment       `json:"attachments,omitempty" gorm:"foreignKey:CompletionID"`
	DirectRewardGrant *DirectRewardGrant           `json:"direct_reward_grant,omitempty" gorm:"foreignKey:CompletionID"`
	CreatedAt         time.Time                    `json:"created_at"`
	UpdatedAt         time.Time                    `json:"updated_at"`
}

func (TaskCompletion) TableName() string {
	return "task_completions"
}

func (tc *TaskCompletion) BeforeSave(tx *gorm.DB) error {
	_ = tx

	switch tc.ApprovalStatus {
	case "", TaskCompletionApprovalStatusPending:
		tc.ApprovalStatus = TaskCompletionApprovalStatusPending
	case TaskCompletionApprovalStatusApproved, TaskCompletionApprovalStatusRejected:
	default:
		return errors.New("invalid approval status")
	}

	if tc.FamilyID == 0 {
		return errors.New("family_id is required")
	}
	if tc.TaskInstanceID == 0 {
		return errors.New("task_instance_id is required")
	}
	if tc.ChildID == 0 {
		return errors.New("child_id is required")
	}
	if tc.CompletedAt.IsZero() {
		tc.CompletedAt = time.Now()
	}

	if tc.EvidenceURL != nil {
		evidenceURL := strings.TrimSpace(*tc.EvidenceURL)
		if evidenceURL == "" {
			tc.EvidenceURL = nil
		} else {
			tc.EvidenceURL = &evidenceURL
		}
	}
	if tc.Note != nil {
		note := strings.TrimSpace(*tc.Note)
		if note == "" {
			tc.Note = nil
		} else {
			tc.Note = &note
		}
	}

	if tc.ApprovalStatus == TaskCompletionApprovalStatusPending {
		if tc.ApprovedBy != nil || tc.ApprovedAt != nil {
			return errors.New("approved_by and approved_at must be null when approval_status is PENDING")
		}
		return nil
	}

	if tc.ApprovedBy == nil || *tc.ApprovedBy == 0 {
		return errors.New("approved_by is required when approval_status is APPROVED or REJECTED")
	}
	if tc.ApprovedAt == nil {
		now := time.Now()
		tc.ApprovedAt = &now
	}
	if tc.ApprovedAt.Before(tc.CompletedAt) {
		return errors.New("approved_at must be after completed_at")
	}

	return nil
}

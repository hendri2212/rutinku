package models

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

type TaskClaimStatus string

const (
	TaskClaimStatusActive    TaskClaimStatus = "ACTIVE"
	TaskClaimStatusReleased  TaskClaimStatus = "RELEASED"
	TaskClaimStatusExpired   TaskClaimStatus = "EXPIRED"
	TaskClaimStatusCompleted TaskClaimStatus = "COMPLETED"
)

type TaskClaim struct {
	ID               uint64          `json:"id" gorm:"primaryKey;type:bigint"`
	TaskInstanceID   uint64          `json:"task_instance_id"`
	TaskInstance     *TaskInstance   `json:"task_instance,omitempty" gorm:"foreignKey:TaskInstanceID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:CASCADE"`
	ClaimedByChildID uint64          `json:"claimed_by_child_id" gorm:"index:idx_task_claims_child_status,priority:1"`
	ClaimedByChild   *User           `json:"claimed_by_child,omitempty" gorm:"foreignKey:ClaimedByChildID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	ClaimedAt        time.Time       `json:"claimed_at"`
	ExpiresAt        *time.Time      `json:"expires_at" gorm:"default:NULL"`
	Status           TaskClaimStatus `json:"status" gorm:"type:ENUM('ACTIVE','RELEASED','EXPIRED','COMPLETED');index:idx_task_claims_child_status,priority:2"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

func (TaskClaim) TableName() string {
	return "task_claims"
}

func (tc *TaskClaim) BeforeSave(tx *gorm.DB) error {
	_ = tx

	switch tc.Status {
	case "", TaskClaimStatusActive:
		tc.Status = TaskClaimStatusActive
	case TaskClaimStatusReleased, TaskClaimStatusExpired, TaskClaimStatusCompleted:
	default:
		return errors.New("invalid task claim status")
	}

	if tc.TaskInstanceID == 0 {
		return errors.New("task_instance_id is required")
	}
	if tc.ClaimedByChildID == 0 {
		return errors.New("claimed_by_child_id is required")
	}
	if tc.ClaimedAt.IsZero() {
		tc.ClaimedAt = time.Now()
	}
	if tc.ExpiresAt != nil && tc.ExpiresAt.Before(tc.ClaimedAt) {
		return errors.New("expires_at must be after claimed_at")
	}

	return nil
}

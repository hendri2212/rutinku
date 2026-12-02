package models

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

type TaskType string

const (
	TaskTypePersonal TaskType = "PERSONAL"
	TaskTypePublic   TaskType = "PUBLIC"
)

type TaskStatus string

const (
	TaskStatusActive   TaskStatus = "ACTIVE"
	TaskStatusArchived TaskStatus = "ARCHIVED"
)

type Task struct {
	ID                    uint64           `json:"id" gorm:"primaryKey;type:bigint"`
	FamilyID              uint64           `json:"family_id" gorm:"index:idx_tasks_family_type_status,priority:1;index:idx_tasks_family_assigned_status,priority:1;index:idx_tasks_family_due_at,priority:1"`
	Family                *Family          `json:"family,omitempty" gorm:"foreignKey:FamilyID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	Type                  TaskType         `json:"type" gorm:"type:ENUM('PERSONAL','PUBLIC');index:idx_tasks_family_type_status,priority:2"`
	Title                 string           `json:"title" gorm:"size:255"`
	Description           *string          `json:"description" gorm:"type:text;default:NULL"`
	CreatedByID           uint64           `json:"created_by" gorm:"column:created_by"`
	CreatedBy             *User            `json:"created_by_user,omitempty" gorm:"foreignKey:CreatedByID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	AssignedChildID       *uint64          `json:"assigned_child_id" gorm:"index:idx_tasks_family_assigned_status,priority:2;default:NULL"`
	AssignedChild         *User            `json:"assigned_child,omitempty" gorm:"foreignKey:AssignedChildID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	RequiresApproval      bool             `json:"requires_approval" gorm:"type:TINYINT(1);default:1"`
	HasReward             bool             `json:"has_reward" gorm:"type:TINYINT(1);default:0"`
	AllowChildUploadProof bool             `json:"allow_child_upload_proof" gorm:"type:TINYINT(1);default:1"`
	MaxProofPhotos        uint8            `json:"max_proof_photos" gorm:"type:TINYINT;default:3"`
	DueAt                 *time.Time       `json:"due_at" gorm:"index:idx_tasks_family_due_at,priority:2;default:NULL"`
	Priority              int8             `json:"priority" gorm:"type:TINYINT;default:0"`
	Status                TaskStatus       `json:"status" gorm:"type:ENUM('ACTIVE','ARCHIVED');index:idx_tasks_family_type_status,priority:3;index:idx_tasks_family_assigned_status,priority:3"`
	Schedules             []TaskSchedule   `json:"schedules,omitempty" gorm:"foreignKey:TaskID"`
	Instances             []TaskInstance   `json:"instances,omitempty" gorm:"foreignKey:TaskID"`
	RewardRule            *TaskRewardRule  `json:"reward_rule,omitempty" gorm:"foreignKey:TaskID"`
	Attachments           []TaskAttachment `json:"attachments,omitempty" gorm:"foreignKey:TaskID"`
	CreatedAt             time.Time        `json:"created_at"`
	UpdatedAt             time.Time        `json:"updated_at"`
}

func (Task) TableName() string {
	return "tasks"
}

func (t *Task) BeforeSave(tx *gorm.DB) error {
	_ = tx

	t.Title = strings.TrimSpace(t.Title)
	if t.Title == "" {
		return errors.New("title is required")
	}

	if t.Description != nil {
		description := strings.TrimSpace(*t.Description)
		if description == "" {
			t.Description = nil
		} else {
			t.Description = &description
		}
	}

	switch t.Type {
	case TaskTypePersonal:
		if t.AssignedChildID == nil {
			return errors.New("assigned_child_id is required for PERSONAL tasks")
		}
	case TaskTypePublic:
		if t.AssignedChildID != nil {
			return errors.New("assigned_child_id must be null for PUBLIC tasks")
		}
	default:
		return errors.New("invalid task type")
	}

	if t.Status == "" {
		t.Status = TaskStatusActive
	}
	if t.MaxProofPhotos == 0 {
		t.MaxProofPhotos = 3
	}

	return nil
}

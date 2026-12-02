package models

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

type TaskInstanceState string

const (
	TaskInstanceStateOpen      TaskInstanceState = "OPEN"
	TaskInstanceStateClaimed   TaskInstanceState = "CLAIMED"
	TaskInstanceStateDone      TaskInstanceState = "DONE"
	TaskInstanceStateExpired   TaskInstanceState = "EXPIRED"
	TaskInstanceStateCancelled TaskInstanceState = "CANCELLED"
)

type TaskInstance struct {
	ID           uint64            `json:"id" gorm:"primaryKey;type:bigint"`
	FamilyID     uint64            `json:"family_id" gorm:"index:idx_task_instances_family_task_scheduled,priority:1;index:idx_task_instances_family_state_scheduled,priority:1"`
	Family       *Family           `json:"family,omitempty" gorm:"foreignKey:FamilyID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	TaskID       uint64            `json:"task_id" gorm:"index:idx_task_instances_family_task_scheduled,priority:2"`
	Task         *Task             `json:"task,omitempty" gorm:"foreignKey:TaskID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:CASCADE"`
	ScheduledFor time.Time         `json:"scheduled_for" gorm:"index:idx_task_instances_family_task_scheduled,priority:3;index:idx_task_instances_family_state_scheduled,priority:3"`
	State        TaskInstanceState `json:"state" gorm:"type:ENUM('OPEN','CLAIMED','DONE','EXPIRED','CANCELLED');index:idx_task_instances_family_state_scheduled,priority:2"`
	Claims       []TaskClaim       `json:"claims,omitempty" gorm:"foreignKey:TaskInstanceID"`
	Completions  []TaskCompletion  `json:"completions,omitempty" gorm:"foreignKey:TaskInstanceID"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

func (TaskInstance) TableName() string {
	return "task_instances"
}

func (ti *TaskInstance) BeforeSave(tx *gorm.DB) error {
	_ = tx

	switch ti.State {
	case "", TaskInstanceStateOpen:
		ti.State = TaskInstanceStateOpen
	case TaskInstanceStateClaimed, TaskInstanceStateDone, TaskInstanceStateExpired, TaskInstanceStateCancelled:
	default:
		return errors.New("invalid task instance state")
	}

	if ti.FamilyID == 0 {
		return errors.New("family_id is required")
	}
	if ti.TaskID == 0 {
		return errors.New("task_id is required")
	}
	if ti.ScheduledFor.IsZero() {
		return errors.New("scheduled_for is required")
	}

	return nil
}

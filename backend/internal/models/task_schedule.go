package models

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

type TaskScheduleType string

const (
	TaskScheduleTypeOnce       TaskScheduleType = "ONCE"
	TaskScheduleTypeDaily      TaskScheduleType = "DAILY"
	TaskScheduleTypeWeekly     TaskScheduleType = "WEEKLY"
	TaskScheduleTypeMonthly    TaskScheduleType = "MONTHLY"
	TaskScheduleTypeCustomCron TaskScheduleType = "CUSTOM_CRON"
)

type TaskSchedule struct {
	ID           uint64           `json:"id" gorm:"primaryKey;type:bigint"`
	TaskID       uint64           `json:"task_id" gorm:"index"`
	Task         *Task            `json:"task,omitempty" gorm:"foreignKey:TaskID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:CASCADE"`
	ScheduleType TaskScheduleType `json:"schedule_type" gorm:"type:ENUM('ONCE','DAILY','WEEKLY','MONTHLY','CUSTOM_CRON')"`
	RRule        *string          `json:"rrule" gorm:"type:text;default:NULL"`
	StartDate    *time.Time       `json:"start_date" gorm:"default:NULL"`
	EndDate      *time.Time       `json:"end_date" gorm:"default:NULL"`
	CreatedAt    time.Time        `json:"created_at"`
}

func (TaskSchedule) TableName() string {
	return "task_schedules"
}

func (s *TaskSchedule) BeforeSave(tx *gorm.DB) error {
	_ = tx

	switch s.ScheduleType {
	case TaskScheduleTypeOnce, TaskScheduleTypeDaily, TaskScheduleTypeWeekly, TaskScheduleTypeMonthly, TaskScheduleTypeCustomCron:
	default:
		return errors.New("invalid schedule type")
	}

	if s.RRule != nil {
		rrule := strings.TrimSpace(*s.RRule)
		if rrule == "" {
			s.RRule = nil
		} else {
			s.RRule = &rrule
		}
	}

	if s.StartDate != nil && s.EndDate != nil && s.EndDate.Before(*s.StartDate) {
		return errors.New("end_date must be after start_date")
	}

	return nil
}

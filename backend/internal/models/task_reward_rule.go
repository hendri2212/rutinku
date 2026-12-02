package models

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

type TaskRewardMode string

const (
	TaskRewardModeNone   TaskRewardMode = "NONE"
	TaskRewardModeDirect TaskRewardMode = "DIRECT"
	TaskRewardModePoints TaskRewardMode = "POINTS"
	TaskRewardModeBoth   TaskRewardMode = "BOTH"
)

type TaskRewardRule struct {
	ID              uint64         `json:"id" gorm:"primaryKey;type:bigint"`
	TaskID          uint64         `json:"task_id" gorm:"uniqueIndex:uidx_task_reward_rules_task"`
	Task            *Task          `json:"task,omitempty" gorm:"foreignKey:TaskID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:CASCADE"`
	RewardMode      TaskRewardMode `json:"reward_mode" gorm:"type:ENUM('NONE','POINTS','DIRECT','BOTH');default:'NONE'"`
	EarnPoints      int            `json:"earn_points" gorm:"default:0"`
	DirectRewardID  *uint64        `json:"direct_reward_id" gorm:"default:NULL"`
	DirectReward    *RewardCatalog `json:"direct_reward,omitempty" gorm:"foreignKey:DirectRewardID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:SET NULL"`
	DirectRewardQty int            `json:"direct_reward_qty" gorm:"default:1"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
}

func (TaskRewardRule) TableName() string {
	return "task_reward_rules"
}

func (r *TaskRewardRule) BeforeSave(tx *gorm.DB) error {
	_ = tx

	switch r.RewardMode {
	case "", TaskRewardModeNone:
		r.RewardMode = TaskRewardModeNone
	case TaskRewardModeDirect, TaskRewardModePoints, TaskRewardModeBoth:
	default:
		return errors.New("invalid reward_mode")
	}

	if r.EarnPoints < 0 {
		return errors.New("earn_points must be >= 0")
	}
	if r.DirectRewardQty <= 0 {
		return errors.New("direct_reward_qty must be > 0")
	}

	switch r.RewardMode {
	case TaskRewardModeNone:
		if r.EarnPoints != 0 {
			return errors.New("earn_points must be 0 when reward_mode is NONE")
		}
		if r.DirectRewardID != nil {
			return errors.New("direct_reward_id must be null when reward_mode is NONE")
		}
	case TaskRewardModePoints:
		if r.EarnPoints <= 0 {
			return errors.New("earn_points must be > 0 when reward_mode is POINTS")
		}
		if r.DirectRewardID != nil {
			return errors.New("direct_reward_id must be null when reward_mode is POINTS")
		}
	case TaskRewardModeDirect:
		if r.EarnPoints != 0 {
			return errors.New("earn_points must be 0 when reward_mode is DIRECT")
		}
		if r.DirectRewardID == nil || *r.DirectRewardID == 0 {
			return errors.New("direct_reward_id is required when reward_mode is DIRECT")
		}
	case TaskRewardModeBoth:
		if r.EarnPoints <= 0 {
			return errors.New("earn_points must be > 0 when reward_mode is BOTH")
		}
		if r.DirectRewardID == nil || *r.DirectRewardID == 0 {
			return errors.New("direct_reward_id is required when reward_mode is BOTH")
		}
	}

	return nil
}

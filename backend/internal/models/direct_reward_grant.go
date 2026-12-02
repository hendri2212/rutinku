package models

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

type DirectRewardGrantStatus string

const (
	DirectRewardGrantStatusGranted   DirectRewardGrantStatus = "GRANTED"
	DirectRewardGrantStatusFulfilled DirectRewardGrantStatus = "FULFILLED"
	DirectRewardGrantStatusCancelled DirectRewardGrantStatus = "CANCELLED"
)

type DirectRewardGrant struct {
	ID           uint64                  `json:"id" gorm:"primaryKey;type:bigint"`
	FamilyID     uint64                  `json:"family_id" gorm:"index:idx_direct_reward_grants_family_child_status_granted,priority:1"`
	Family       *Family                 `json:"family,omitempty" gorm:"foreignKey:FamilyID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	CompletionID uint64                  `json:"completion_id" gorm:"uniqueIndex:uidx_direct_reward_grants_completion"`
	Completion   *TaskCompletion         `json:"completion,omitempty" gorm:"foreignKey:CompletionID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	ChildID      uint64                  `json:"child_id" gorm:"index:idx_direct_reward_grants_family_child_status_granted,priority:2"`
	Child        *User                   `json:"child,omitempty" gorm:"foreignKey:ChildID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	RewardID     uint64                  `json:"reward_id"`
	Reward       *RewardCatalog          `json:"reward,omitempty" gorm:"foreignKey:RewardID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	Qty          int                     `json:"qty" gorm:"default:1"`
	Status       DirectRewardGrantStatus `json:"status" gorm:"type:ENUM('GRANTED','FULFILLED','CANCELLED');default:'GRANTED';index:idx_direct_reward_grants_family_child_status_granted,priority:3"`
	GrantedAt    time.Time               `json:"granted_at" gorm:"index:idx_direct_reward_grants_family_child_status_granted,priority:4"`
	FulfilledAt  *time.Time              `json:"fulfilled_at" gorm:"default:NULL"`
	Note         *string                 `json:"note" gorm:"type:text;default:NULL"`
	CreatedAt    time.Time               `json:"created_at"`
	UpdatedAt    time.Time               `json:"updated_at"`
}

func (DirectRewardGrant) TableName() string {
	return "direct_reward_grants"
}

func (g *DirectRewardGrant) BeforeSave(tx *gorm.DB) error {
	_ = tx

	switch g.Status {
	case "", DirectRewardGrantStatusGranted:
		g.Status = DirectRewardGrantStatusGranted
	case DirectRewardGrantStatusFulfilled, DirectRewardGrantStatusCancelled:
	default:
		return errors.New("invalid direct reward grant status")
	}

	if g.Qty <= 0 {
		return errors.New("qty must be > 0")
	}
	if g.GrantedAt.IsZero() {
		g.GrantedAt = time.Now()
	}

	if g.Note != nil {
		n := strings.TrimSpace(*g.Note)
		if n == "" {
			g.Note = nil
		} else {
			g.Note = &n
		}
	}

	if g.Status == DirectRewardGrantStatusGranted && g.FulfilledAt != nil {
		return errors.New("fulfilled_at must be null when status is GRANTED")
	}
	if g.FulfilledAt != nil && g.FulfilledAt.Before(g.GrantedAt) {
		return errors.New("fulfilled_at must be after granted_at")
	}

	return nil
}

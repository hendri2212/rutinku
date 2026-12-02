package models

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

type RewardRedemptionStatus string

const (
	RewardRedemptionStatusRequested RewardRedemptionStatus = "REQUESTED"
	RewardRedemptionStatusApproved  RewardRedemptionStatus = "APPROVED"
	RewardRedemptionStatusRejected  RewardRedemptionStatus = "REJECTED"
	RewardRedemptionStatusFulfilled RewardRedemptionStatus = "FULFILLED"
	RewardRedemptionStatusCancelled RewardRedemptionStatus = "CANCELLED"
)

type RewardRedemption struct {
	ID             uint64                 `json:"id" gorm:"primaryKey;type:bigint"`
	FamilyID       uint64                 `json:"family_id" gorm:"index:idx_reward_redemptions_family_child_status_requested,priority:1"`
	Family         *Family                `json:"family,omitempty" gorm:"foreignKey:FamilyID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	ChildID        uint64                 `json:"child_id" gorm:"index:idx_reward_redemptions_family_child_status_requested,priority:2"`
	Child          *User                  `json:"child,omitempty" gorm:"foreignKey:ChildID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	RewardID       uint64                 `json:"reward_id"`
	Reward         *RewardCatalog         `json:"reward,omitempty" gorm:"foreignKey:RewardID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	PointsCost     int                    `json:"points_cost"`
	Status         RewardRedemptionStatus `json:"status" gorm:"type:ENUM('REQUESTED','APPROVED','REJECTED','FULFILLED','CANCELLED');index:idx_reward_redemptions_family_child_status_requested,priority:3"`
	RequestedAt    time.Time              `json:"requested_at" gorm:"index:idx_reward_redemptions_family_child_status_requested,priority:4"`
	ApprovedBy     *uint64                `json:"approved_by" gorm:"default:NULL"`
	ApprovedByUser *User                  `json:"approved_by_user,omitempty" gorm:"foreignKey:ApprovedBy;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	ApprovedAt     *time.Time             `json:"approved_at" gorm:"default:NULL"`
	FulfilledAt    *time.Time             `json:"fulfilled_at" gorm:"default:NULL"`
	Note           *string                `json:"note" gorm:"type:text;default:NULL"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
}

func (RewardRedemption) TableName() string {
	return "reward_redemptions"
}

func (r *RewardRedemption) BeforeSave(tx *gorm.DB) error {
	_ = tx

	switch r.Status {
	case "", RewardRedemptionStatusRequested:
		r.Status = RewardRedemptionStatusRequested
	case RewardRedemptionStatusApproved, RewardRedemptionStatusRejected, RewardRedemptionStatusFulfilled, RewardRedemptionStatusCancelled:
	default:
		return errors.New("invalid reward redemption status")
	}

	if r.PointsCost < 0 {
		return errors.New("points_cost must be >= 0")
	}
	if r.RequestedAt.IsZero() {
		r.RequestedAt = time.Now()
	}

	if r.Note != nil {
		n := strings.TrimSpace(*r.Note)
		if n == "" {
			r.Note = nil
		} else {
			r.Note = &n
		}
	}

	return nil
}

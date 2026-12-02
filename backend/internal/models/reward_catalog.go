package models

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

type RewardType string

const (
	RewardTypeScreenTime RewardType = "SCREEN_TIME"
	RewardTypeMoney      RewardType = "MONEY"
	RewardTypeCustom     RewardType = "CUSTOM"
)

type RewardCatalog struct {
	ID          uint64              `json:"id" gorm:"primaryKey;type:bigint"`
	FamilyID    uint64              `json:"family_id" gorm:"index:idx_reward_catalog_family_active,priority:1"`
	Family      *Family             `json:"family,omitempty" gorm:"foreignKey:FamilyID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	Name        string              `json:"name" gorm:"size:255"`
	RewardType  RewardType          `json:"reward_type" gorm:"type:ENUM('SCREEN_TIME','MONEY','CUSTOM')"`
	ValueInt    *int                `json:"value_int" gorm:"default:NULL"`
	Currency    *string             `json:"currency" gorm:"size:8;default:'IDR'"`
	Description *string             `json:"description" gorm:"type:text;default:NULL"`
	CostPoints  int                 `json:"cost_points" gorm:"default:0"`
	IsActive    bool                `json:"is_active" gorm:"type:TINYINT(1);default:1;index:idx_reward_catalog_family_active,priority:2"`
	Redemptions []RewardRedemption  `json:"redemptions,omitempty" gorm:"foreignKey:RewardID"`
	Grants      []DirectRewardGrant `json:"grants,omitempty" gorm:"foreignKey:RewardID"`
	CreatedAt   time.Time           `json:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at"`
}

func (RewardCatalog) TableName() string {
	return "reward_catalog"
}

func (r *RewardCatalog) BeforeSave(tx *gorm.DB) error {
	_ = tx

	r.Name = strings.TrimSpace(r.Name)
	if r.Name == "" {
		return errors.New("name is required")
	}

	switch r.RewardType {
	case RewardTypeScreenTime, RewardTypeMoney, RewardTypeCustom:
	default:
		return errors.New("invalid reward_type")
	}

	if r.CostPoints < 0 {
		return errors.New("cost_points must be >= 0")
	}
	if r.ValueInt != nil && *r.ValueInt < 0 {
		return errors.New("value_int must be >= 0")
	}

	if r.Currency != nil {
		c := strings.TrimSpace(*r.Currency)
		if c == "" {
			c = "IDR"
		}
		r.Currency = &c
	}

	if r.Description != nil {
		d := strings.TrimSpace(*r.Description)
		if d == "" {
			r.Description = nil
		} else {
			r.Description = &d
		}
	}

	return nil
}

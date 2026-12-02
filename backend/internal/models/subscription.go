package models

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

type SubscriptionStatus string

const (
	SubscriptionStatusActive    SubscriptionStatus = "ACTIVE"
	SubscriptionStatusPastDue   SubscriptionStatus = "PAST_DUE"
	SubscriptionStatusCancelled SubscriptionStatus = "CANCELLED"
)

type SubscriptionProvider string

const (
	SubscriptionProviderStripe    SubscriptionProvider = "STRIPE"
	SubscriptionProviderMidtrans  SubscriptionProvider = "MIDTRANS"
	SubscriptionProviderAppStore  SubscriptionProvider = "APPSTORE"
	SubscriptionProviderPlayStore SubscriptionProvider = "PLAYSTORE"
)

type Subscription struct {
	ID               uint64               `json:"id" gorm:"primaryKey;type:bigint"`
	FamilyID         uint64               `json:"family_id" gorm:"index"`
	Family           *Family              `json:"family,omitempty" gorm:"foreignKey:FamilyID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	PlanID           uint64               `json:"plan_id" gorm:"index"`
	Plan             *Plan                `json:"plan,omitempty" gorm:"foreignKey:PlanID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	Status           SubscriptionStatus   `json:"status" gorm:"type:ENUM('ACTIVE','PAST_DUE','CANCELLED')"`
	StartedAt        time.Time            `json:"started_at"`
	CurrentPeriodEnd time.Time            `json:"current_period_end"`
	Provider         SubscriptionProvider `json:"provider" gorm:"type:ENUM('STRIPE','MIDTRANS','APPSTORE','PLAYSTORE')"`
	ProviderSubID    *string              `json:"provider_sub_id" gorm:"size:255;default:NULL"`
	CreatedAt        time.Time            `json:"created_at"`
	UpdatedAt        time.Time            `json:"updated_at"`
}

func (Subscription) TableName() string {
	return "subscriptions"
}

func (s *Subscription) BeforeSave(tx *gorm.DB) error {
	_ = tx

	switch s.Status {
	case "", SubscriptionStatusActive:
		s.Status = SubscriptionStatusActive
	case SubscriptionStatusPastDue, SubscriptionStatusCancelled:
	default:
		return errors.New("invalid subscription status")
	}

	switch s.Provider {
	case SubscriptionProviderStripe, SubscriptionProviderMidtrans, SubscriptionProviderAppStore, SubscriptionProviderPlayStore:
	default:
		return errors.New("invalid subscription provider")
	}

	if s.StartedAt.IsZero() {
		s.StartedAt = time.Now()
	}
	if s.CurrentPeriodEnd.IsZero() {
		return errors.New("current_period_end is required")
	}
	if s.CurrentPeriodEnd.Before(s.StartedAt) {
		return errors.New("current_period_end must be after started_at")
	}

	return nil
}

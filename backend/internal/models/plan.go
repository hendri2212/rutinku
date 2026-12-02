package models

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

type PlanCode string

const (
	PlanCodeFree PlanCode = "FREE"
	PlanCodePlus PlanCode = "PLUS"
	PlanCodePro  PlanCode = "PRO"
)

type Plan struct {
	ID            uint64         `json:"id" gorm:"primaryKey;type:bigint"`
	Code          PlanCode       `json:"code" gorm:"type:ENUM('FREE','PLUS','PRO');uniqueIndex:uidx_plans_code"`
	Name          string         `json:"name" gorm:"size:100"`
	PriceMonthly  int            `json:"price_monthly" gorm:"default:0"`
	Currency      string         `json:"currency" gorm:"size:8;default:'IDR'"`
	LimitsJSON    string         `json:"limits_json" gorm:"type:json"`
	Subscriptions []Subscription `json:"subscriptions,omitempty" gorm:"foreignKey:PlanID"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

func (Plan) TableName() string {
	return "plans"
}

func (p *Plan) BeforeSave(tx *gorm.DB) error {
	_ = tx

	switch p.Code {
	case PlanCodeFree, PlanCodePlus, PlanCodePro:
	default:
		return errors.New("invalid plan code")
	}

	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		return errors.New("name is required")
	}

	p.Currency = strings.TrimSpace(p.Currency)
	if p.Currency == "" {
		p.Currency = "IDR"
	}

	if p.PriceMonthly < 0 {
		return errors.New("price_monthly must be >= 0")
	}

	p.LimitsJSON = strings.TrimSpace(p.LimitsJSON)
	if p.LimitsJSON == "" {
		p.LimitsJSON = "{}"
	}

	return nil
}

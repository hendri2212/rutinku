package models

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

type WalletDirection string

const (
	WalletDirectionCredit WalletDirection = "CREDIT"
	WalletDirectionDebit  WalletDirection = "DEBIT"
)

type WalletReason string

const (
	WalletReasonTaskApproved WalletReason = "TASK_APPROVED"
	WalletReasonRewardRedeem WalletReason = "REWARD_REDEEM"
	WalletReasonAdminAdjust  WalletReason = "ADMIN_ADJUST"
	WalletReasonReversal     WalletReason = "REVERSAL"
)

type WalletLedger struct {
	ID        uint64          `json:"id" gorm:"primaryKey;type:bigint"`
	FamilyID  uint64          `json:"family_id" gorm:"index:idx_wallet_ledger_family_child_created,priority:1"`
	Family    *Family         `json:"family,omitempty" gorm:"foreignKey:FamilyID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	ChildID   uint64          `json:"child_id" gorm:"index:idx_wallet_ledger_family_child_created,priority:2"`
	Child     *User           `json:"child,omitempty" gorm:"foreignKey:ChildID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	Direction WalletDirection `json:"direction" gorm:"type:ENUM('CREDIT','DEBIT')"`
	Amount    int             `json:"amount"`
	Reason    WalletReason    `json:"reason" gorm:"type:ENUM('TASK_APPROVED','REWARD_REDEEM','ADMIN_ADJUST','REVERSAL');uniqueIndex:uidx_wallet_ledger_reason_ref,priority:1"`
	RefTable  string          `json:"ref_table" gorm:"size:32;uniqueIndex:uidx_wallet_ledger_reason_ref,priority:2"`
	RefID     uint64          `json:"ref_id" gorm:"type:bigint;uniqueIndex:uidx_wallet_ledger_reason_ref,priority:3"`
	CreatedAt time.Time       `json:"created_at" gorm:"index:idx_wallet_ledger_family_child_created,priority:3"`
}

func (WalletLedger) TableName() string {
	return "wallet_ledger"
}

func (w *WalletLedger) BeforeSave(tx *gorm.DB) error {
	_ = tx

	switch w.Direction {
	case WalletDirectionCredit, WalletDirectionDebit:
	default:
		return errors.New("invalid direction")
	}

	switch w.Reason {
	case WalletReasonTaskApproved, WalletReasonRewardRedeem, WalletReasonAdminAdjust, WalletReasonReversal:
	default:
		return errors.New("invalid reason")
	}

	w.RefTable = strings.TrimSpace(w.RefTable)
	if w.RefTable == "" {
		return errors.New("ref_table is required")
	}
	if len(w.RefTable) > 32 {
		return errors.New("ref_table max length is 32")
	}

	if w.Amount <= 0 {
		return errors.New("amount must be > 0")
	}
	if w.CreatedAt.IsZero() {
		w.CreatedAt = time.Now()
	}

	return nil
}

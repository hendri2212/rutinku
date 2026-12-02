package models

import "time"

type Family struct {
	ID                 uint64              `json:"id" gorm:"primaryKey;type:bigint"`
	Name               string              `json:"name" gorm:"size:100;not null"`
	Timezone           string              `json:"timezone" gorm:"size:50;not null;default:'Asia/Jakarta'"`
	RewardCatalog      []RewardCatalog     `json:"reward_catalog,omitempty" gorm:"foreignKey:FamilyID"`
	RewardRedemptions  []RewardRedemption  `json:"reward_redemptions,omitempty" gorm:"foreignKey:FamilyID"`
	DirectRewardGrants []DirectRewardGrant `json:"direct_reward_grants,omitempty" gorm:"foreignKey:FamilyID"`
	WalletLedger       []WalletLedger      `json:"wallet_ledger,omitempty" gorm:"foreignKey:FamilyID"`
	Subscriptions      []Subscription      `json:"subscriptions,omitempty" gorm:"foreignKey:FamilyID"`
	CreatedAt          time.Time           `json:"created_at"`
	UpdatedAt          time.Time           `json:"updated_at"`
}

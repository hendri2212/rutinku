package models

import "time"

type UserRole string

const (
	UserRoleParent UserRole = "PARENT"
	UserRoleChild  UserRole = "CHILD"
)

type UserLoginType string

const (
	UserLoginTypeEmail  UserLoginType = "EMAIL"
	UserLoginTypePhone  UserLoginType = "PHONE"
	UserLoginTypeGoogle UserLoginType = "GOOGLE"
	UserLoginTypeApple  UserLoginType = "APPLE"
	UserLoginTypePin    UserLoginType = "PIN"
)

type UserStatus string

const (
	UserStatusActive    UserStatus = "ACTIVE"
	UserStatusSuspended UserStatus = "SUSPENDED"
)

type User struct {
	ID                    uint64                 `json:"id" gorm:"primaryKey;type:bigint"`
	FamilyID              uint64                 `json:"family_id" gorm:"index:idx_users_family_role,priority:1;uniqueIndex:uidx_users_family_email,priority:1;uniqueIndex:uidx_users_family_phone,priority:1"`
	Family                *Family                `json:"family" gorm:"foreignKey:FamilyID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	Role                  UserRole               `json:"role" gorm:"type:ENUM('PARENT','CHILD');index:idx_users_family_role,priority:2"`
	DisplayName           string                 `json:"display_name" gorm:"size:100"`
	AvatarURL             *string                `json:"avatar_url" gorm:"default:NULL"`
	LoginType             UserLoginType          `json:"login_type" gorm:"type:ENUM('EMAIL','PHONE','GOOGLE','APPLE','PIN')"`
	Email                 *string                `json:"email" gorm:"size:100;uniqueIndex:uidx_users_family_email,priority:2"`
	Phone                 *string                `json:"phone" gorm:"size:25;uniqueIndex:uidx_users_family_phone,priority:2"`
	PinHash               *string                `json:"-" gorm:"size:255;default:NULL"`
	Status                UserStatus             `json:"status" gorm:"type:ENUM('ACTIVE','SUSPENDED')"`
	Completions           []TaskCompletion       `json:"completions,omitempty" gorm:"foreignKey:ChildID"`
	Approvals             []TaskCompletion       `json:"approvals,omitempty" gorm:"foreignKey:ApprovedBy"`
	TaskAttachments       []TaskAttachment       `json:"task_attachments,omitempty" gorm:"foreignKey:UploaderUserID"`
	CompletionAttachments []CompletionAttachment `json:"completion_attachments,omitempty" gorm:"foreignKey:UploaderChildID"`
	Redemptions           []RewardRedemption     `json:"redemptions,omitempty" gorm:"foreignKey:ChildID"`
	RedemptionApprovals   []RewardRedemption     `json:"redemption_approvals,omitempty" gorm:"foreignKey:ApprovedBy"`
	DirectRewardGrants    []DirectRewardGrant    `json:"direct_reward_grants,omitempty" gorm:"foreignKey:ChildID"`
	WalletLedger          []WalletLedger         `json:"wallet_ledger,omitempty" gorm:"foreignKey:ChildID"`
	CreatedAt             time.Time              `json:"created_at"`
	UpdatedAt             time.Time              `json:"updated_at"`
}

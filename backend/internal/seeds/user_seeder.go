package seeds

import (
	"time"

	"default/internal/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// SeedSuperAdmin membuat parent user default untuk family pertama
func SeedSuperAdmin(db *gorm.DB) error {
	// Cek dulu apakah user parent sudah ada
	var count int64
	db.Model(&models.User{}).
		Where("role = ?", string(models.UserRoleParent)).
		Count(&count)
	if count > 0 {
		return nil // sudah pernah di‐seed
	}

	// Hash default PIN (ganti dengan env var jika perlu)
	pinHash, err := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	var family models.Family
	if err := db.Order("id asc").First(&family).Error; err != nil {
		return err
	}

	email := "admin@rutinku.local"
	super := models.User{
		FamilyID:    family.ID,
		Role:        models.UserRoleParent,
		DisplayName: "Parent Admin",
		LoginType:   models.UserLoginTypeEmail,
		Email:       &email,
		PinHash:     ptrString(string(pinHash)),
		Status:      models.UserStatusActive,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	return db.Create(&super).Error
}

func ptrString(v string) *string {
	return &v
}

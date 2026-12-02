package seeds

import "gorm.io/gorm"

func SeedAll(db *gorm.DB) {
	SeedFamilies(db)
	SeedSuperAdmin(db)
}

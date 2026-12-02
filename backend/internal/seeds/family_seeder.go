package seeds

import (
	"default/internal/models"

	"gorm.io/gorm"
)

func SeedFamilies(db *gorm.DB) {
	var count int64
	db.Model(&models.Family{}).Count(&count)
	if count == 0 {
		families := []models.Family{
			{Name: "Default Family", Timezone: "Asia/Makassar"},
		}
		db.Create(&families)
	}
}

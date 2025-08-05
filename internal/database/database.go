package database

import (
	"go-habit-tracker/internal/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDatabase() error {
	var err error
	DB, err = gorm.Open(sqlite.Open("habits.db"), &gorm.Config{})
	if err != nil {
		return err
	}

	// Auto-migrate the schema
	err = DB.AutoMigrate(&models.Category{}, &models.Habit{}, &models.Completion{})
	if err != nil {
		return err
	}

	// Create default categories
	createDefaultCategories()

	return nil
}

func createDefaultCategories() {
	var count int64
	DB.Model(&models.Category{}).Count(&count)

	if count == 0 {
		defaultCategories := []models.Category{
			{Name: "Health", Color: "#10B981"},
			{Name: "Productivity", Color: "#3B82F6"},
			{Name: "Learning", Color: "#8B5CF6"},
			{Name: "Fitness", Color: "#EF4444"},
			{Name: "Mindfulness", Color: "#F59E0B"},
		}

		for _, category := range defaultCategories {
			DB.Create(&category)
		}
	}
}

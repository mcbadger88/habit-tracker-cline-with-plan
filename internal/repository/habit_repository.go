package repository

import (
	"go-habit-tracker/internal/database"
	"go-habit-tracker/internal/models"
	"time"
)

type HabitRepository struct{}

func NewHabitRepository() *HabitRepository {
	return &HabitRepository{}
}

func (r *HabitRepository) GetAllHabits() ([]models.Habit, error) {
	var habits []models.Habit
	err := database.DB.Preload("Category").Preload("Completions").Find(&habits).Error
	return habits, err
}

func (r *HabitRepository) GetHabitByID(id uint) (*models.Habit, error) {
	var habit models.Habit
	err := database.DB.Preload("Category").Preload("Completions").First(&habit, id).Error
	if err != nil {
		return nil, err
	}
	return &habit, nil
}

func (r *HabitRepository) CreateHabit(habit *models.Habit) error {
	return database.DB.Create(habit).Error
}

func (r *HabitRepository) UpdateHabit(habit *models.Habit) error {
	return database.DB.Save(habit).Error
}

func (r *HabitRepository) DeleteHabit(id uint) error {
	// Delete all completions first
	database.DB.Where("habit_id = ?", id).Delete(&models.Completion{})
	// Then delete the habit
	return database.DB.Delete(&models.Habit{}, id).Error
}

func (r *HabitRepository) GetAllCategories() ([]models.Category, error) {
	var categories []models.Category
	err := database.DB.Find(&categories).Error
	return categories, err
}

func (r *HabitRepository) CreateCompletion(completion *models.Completion) error {
	// Check if completion already exists for this date
	var existing models.Completion
	err := database.DB.Where("habit_id = ? AND DATE(completed_date) = DATE(?)",
		completion.HabitID, completion.CompletedDate).First(&existing).Error

	if err == nil {
		// Update existing completion
		existing.Notes = completion.Notes
		return database.DB.Save(&existing).Error
	}

	return database.DB.Create(completion).Error
}

func (r *HabitRepository) DeleteCompletion(habitID uint, date time.Time) error {
	return database.DB.Where("habit_id = ? AND DATE(completed_date) = DATE(?)",
		habitID, date).Delete(&models.Completion{}).Error
}

func (r *HabitRepository) GetCompletionsByHabitID(habitID uint) ([]models.Completion, error) {
	var completions []models.Completion
	err := database.DB.Where("habit_id = ?", habitID).Order("completed_date DESC").Find(&completions).Error
	return completions, err
}

func (r *HabitRepository) GetCompletionsByDateRange(habitID uint, startDate, endDate time.Time) ([]models.Completion, error) {
	var completions []models.Completion
	err := database.DB.Where("habit_id = ? AND completed_date BETWEEN ? AND ?",
		habitID, startDate, endDate).Find(&completions).Error
	return completions, err
}

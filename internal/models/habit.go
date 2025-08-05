package models

import (
	"time"
)

type Category struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"not null"`
	Color     string    `json:"color" gorm:"default:'#3B82F6'"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Habits    []Habit   `json:"habits,omitempty" gorm:"foreignKey:CategoryID"`
}

type Habit struct {
	ID           uint         `json:"id" gorm:"primaryKey"`
	Name         string       `json:"name" gorm:"not null"`
	Description  string       `json:"description"`
	CategoryID   uint         `json:"category_id"`
	Category     Category     `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
	WeeklyTarget int          `json:"weekly_target" gorm:"default:7"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
	Completions  []Completion `json:"completions,omitempty" gorm:"foreignKey:HabitID"`
}

type Completion struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	HabitID       uint      `json:"habit_id" gorm:"not null"`
	Habit         Habit     `json:"habit,omitempty" gorm:"foreignKey:HabitID"`
	CompletedDate time.Time `json:"completed_date" gorm:"not null"`
	Notes         string    `json:"notes"`
	CreatedAt     time.Time `json:"created_at"`
}

// HabitStats represents statistics for a habit
type HabitStats struct {
	HabitID          uint    `json:"habit_id"`
	CurrentStreak    int     `json:"current_streak"`
	LongestStreak    int     `json:"longest_streak"`
	WeeklyProgress   int     `json:"weekly_progress"`
	CompletionRate   float64 `json:"completion_rate"`
	TotalCompletions int     `json:"total_completions"`
}

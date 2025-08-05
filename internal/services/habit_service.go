package services

import (
	"go-habit-tracker/internal/models"
	"go-habit-tracker/internal/repository"
	"time"
)

type HabitService struct {
	repo *repository.HabitRepository
}

func NewHabitService() *HabitService {
	return &HabitService{
		repo: repository.NewHabitRepository(),
	}
}

func (s *HabitService) GetAllHabits() ([]models.Habit, error) {
	return s.repo.GetAllHabits()
}

func (s *HabitService) GetHabitByID(id uint) (*models.Habit, error) {
	return s.repo.GetHabitByID(id)
}

func (s *HabitService) CreateHabit(habit *models.Habit) error {
	return s.repo.CreateHabit(habit)
}

func (s *HabitService) UpdateHabit(habit *models.Habit) error {
	return s.repo.UpdateHabit(habit)
}

func (s *HabitService) DeleteHabit(id uint) error {
	return s.repo.DeleteHabit(id)
}

func (s *HabitService) GetAllCategories() ([]models.Category, error) {
	return s.repo.GetAllCategories()
}

func (s *HabitService) CompleteHabit(habitID uint, date time.Time, notes string) error {
	completion := &models.Completion{
		HabitID:       habitID,
		CompletedDate: date,
		Notes:         notes,
		CreatedAt:     time.Now(),
	}
	return s.repo.CreateCompletion(completion)
}

func (s *HabitService) UncompleteHabit(habitID uint, date time.Time) error {
	return s.repo.DeleteCompletion(habitID, date)
}

func (s *HabitService) GetHabitStats(habitID uint) (*models.HabitStats, error) {
	completions, err := s.repo.GetCompletionsByHabitID(habitID)
	if err != nil {
		return nil, err
	}

	habit, err := s.repo.GetHabitByID(habitID)
	if err != nil {
		return nil, err
	}

	stats := &models.HabitStats{
		HabitID:          habitID,
		TotalCompletions: len(completions),
	}

	if len(completions) == 0 {
		return stats, nil
	}

	// Calculate streaks
	stats.CurrentStreak = s.calculateCurrentStreak(completions)
	stats.LongestStreak = s.calculateLongestStreak(completions)

	// Calculate weekly progress
	stats.WeeklyProgress = s.calculateWeeklyProgress(completions)

	// Calculate completion rate (last 30 days)
	stats.CompletionRate = s.calculateCompletionRate(completions, habit.WeeklyTarget)

	return stats, nil
}

func (s *HabitService) calculateCurrentStreak(completions []models.Completion) int {
	if len(completions) == 0 {
		return 0
	}

	// Sort completions by date (most recent first)
	now := time.Now()
	streak := 0
	currentDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	// Check if today is completed
	todayCompleted := false
	for _, completion := range completions {
		completionDate := time.Date(completion.CompletedDate.Year(), completion.CompletedDate.Month(), completion.CompletedDate.Day(), 0, 0, 0, 0, completion.CompletedDate.Location())
		if completionDate.Equal(currentDate) {
			todayCompleted = true
			break
		}
	}

	// If today is not completed, start from yesterday
	if !todayCompleted {
		currentDate = currentDate.AddDate(0, 0, -1)
	}

	// Count consecutive days
	for {
		found := false
		for _, completion := range completions {
			completionDate := time.Date(completion.CompletedDate.Year(), completion.CompletedDate.Month(), completion.CompletedDate.Day(), 0, 0, 0, 0, completion.CompletedDate.Location())
			if completionDate.Equal(currentDate) {
				found = true
				streak++
				break
			}
		}
		if !found {
			break
		}
		currentDate = currentDate.AddDate(0, 0, -1)
	}

	return streak
}

func (s *HabitService) calculateLongestStreak(completions []models.Completion) int {
	if len(completions) == 0 {
		return 0
	}

	// Create a map of completion dates
	completionDates := make(map[string]bool)
	for _, completion := range completions {
		dateStr := completion.CompletedDate.Format("2006-01-02")
		completionDates[dateStr] = true
	}

	// Find the longest streak
	longestStreak := 0
	currentStreak := 0

	// Get the earliest and latest dates
	earliest := completions[len(completions)-1].CompletedDate
	latest := completions[0].CompletedDate

	for d := earliest; d.Before(latest.AddDate(0, 0, 1)); d = d.AddDate(0, 0, 1) {
		dateStr := d.Format("2006-01-02")
		if completionDates[dateStr] {
			currentStreak++
			if currentStreak > longestStreak {
				longestStreak = currentStreak
			}
		} else {
			currentStreak = 0
		}
	}

	return longestStreak
}

func (s *HabitService) calculateWeeklyProgress(completions []models.Completion) int {
	now := time.Now()
	weekStart := now.AddDate(0, 0, -int(now.Weekday()))
	weekStart = time.Date(weekStart.Year(), weekStart.Month(), weekStart.Day(), 0, 0, 0, 0, weekStart.Location())

	count := 0
	for _, completion := range completions {
		if completion.CompletedDate.After(weekStart) || completion.CompletedDate.Equal(weekStart) {
			count++
		}
	}

	return count
}

func (s *HabitService) calculateCompletionRate(completions []models.Completion, weeklyTarget int) float64 {
	if weeklyTarget == 0 {
		return 0
	}

	// Calculate for the last 30 days
	thirtyDaysAgo := time.Now().AddDate(0, 0, -30)
	recentCompletions := 0

	for _, completion := range completions {
		if completion.CompletedDate.After(thirtyDaysAgo) {
			recentCompletions++
		}
	}

	// Calculate expected completions in 30 days
	expectedCompletions := float64(weeklyTarget) * (30.0 / 7.0)
	if expectedCompletions == 0 {
		return 0
	}

	rate := float64(recentCompletions) / expectedCompletions * 100
	if rate > 100 {
		rate = 100
	}

	return rate
}

func (s *HabitService) GetDashboardData() (map[string]interface{}, error) {
	habits, err := s.GetAllHabits()
	if err != nil {
		return nil, err
	}

	totalHabits := len(habits)
	completedToday := 0
	totalStreak := 0

	for _, habit := range habits {
		// Check if completed today
		today := time.Now()
		todayStart := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, today.Location())
		todayEnd := todayStart.AddDate(0, 0, 1)

		completions, _ := s.repo.GetCompletionsByDateRange(habit.ID, todayStart, todayEnd)
		if len(completions) > 0 {
			completedToday++
		}

		// Add to total streak
		stats, _ := s.GetHabitStats(habit.ID)
		if stats != nil {
			totalStreak += stats.CurrentStreak
		}
	}

	completionRate := 0.0
	if totalHabits > 0 {
		completionRate = float64(completedToday) / float64(totalHabits) * 100
	}

	return map[string]interface{}{
		"total_habits":    totalHabits,
		"completed_today": completedToday,
		"total_streak":    totalStreak,
		"completion_rate": completionRate,
	}, nil
}

package services

import (
	"vitality-pulse/internal/db"
	"vitality-pulse/internal/models"
	"fmt"
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// AnalyticsService handles all analytics calculations
type AnalyticsService struct {
	db *gorm.DB
}

func NewAnalyticsService() *AnalyticsService {
	return &AnalyticsService{
		db: db.GetDB(),
	}
}

// GetDailyStats calculates daily statistics for a user
func (s *AnalyticsService) GetDailyStats(userID int64, date time.Time) (*models.DashboardStats, error) {
	stats := &models.DashboardStats{
		Date:           date.Format("2006-01-02"),
		StreakData:     []models.StreakInfo{},
		MacroBreakdown: models.MacroStats{},
	}

	// Get today's food logs
	var foodLogs []models.FoodLog
	s.db.Where("user_id = ? AND DATE(date) = ?", userID, date.Format("2006-01-02")).Find(&foodLogs)

	// Calculate calories and macros
	for _, log := range foodLogs {
		stats.TotalCalories += log.Calories
		stats.MacroBreakdown.Protein += log.Protein
		stats.MacroBreakdown.Carbs += log.Carbs
		stats.MacroBreakdown.Fat += log.Fat
	}

	// Get user's calorie goal
	var user models.User
	s.db.First(&user, userID)
	// Note: You'll need to add DailyCalorieGoal field to User model

	stats.CaloriesRemaining = 2000 - stats.TotalCalories // Default 2000
	if stats.CaloriesRemaining < 0 {
		stats.CaloriesRemaining = 0
	}

	// Check if morning routine completed
	var morningRoutine models.MorningRoutine
	result := s.db.Where("user_id = ? AND DATE(date) = ?", userID, date.Format("2006-01-02")).First(&morningRoutine)
	stats.MorningRoutineCompleted = result.RowsAffected > 0

	// Get active goals
	var activeGoals []models.ActivityTarget
	s.db.Where("user_id = ? AND status = ?", userID, "active").Find(&activeGoals)
	stats.ActiveGoals = len(activeGoals)

	// Get completed goals
	var completedGoals []models.ActivityTarget
	s.db.Where("user_id = ? AND status = ?", userID, "completed").Find(&completedGoals)
	stats.CompletedGoals = len(completedGoals)

	// Get habit streaks
	var streaks []models.HabitStreak
	s.db.Where("user_id = ?", userID).Find(&streaks)
	for _, streak := range streaks {
		stats.StreakData = append(stats.StreakData, models.StreakInfo{
			HabitName:     streak.HabitName,
			CurrentStreak: streak.CurrentStreak,
			BestStreak:    streak.BestStreak,
		})
	}

	return stats, nil
}

// GetWeeklyStats calculates statistics for a week
func (s *AnalyticsService) GetWeeklyStats(userID int64, weekStart time.Time) (*models.WeeklyReport, error) {
	weekEnd := weekStart.AddDate(0, 0, 6)

	report := &models.WeeklyReport{
		UserID:    userID,
		WeekStart: weekStart,
		WeekEnd:   weekEnd,
	}

	// Get total calories for the week
	var totalCalories int64
	s.db.Model(&models.FoodLog{}).
		Where("user_id = ? AND date BETWEEN ? AND ?", userID, weekStart, weekEnd).
		Select("COALESCE(SUM(calories), 0)").
		Row().
		Scan(&totalCalories)
	report.TotalCalories = int(totalCalories)

	// Calculate average daily calories
	daysInWeek := 7
	if report.TotalCalories > 0 {
		report.AvgCaloriesPerDay = float64(report.TotalCalories) / float64(daysInWeek)
	}

	// Get food logs count
	var foodLogsCount int64
	s.db.Model(&models.FoodLog{}).
		Where("user_id = ? AND date BETWEEN ? AND ?", userID, weekStart, weekEnd).
		Count(&foodLogsCount)
	report.FoodLogsCount = int(foodLogsCount)

	// Get morning routine completion rate
	var routinesCount, completedRoutines int64
	s.db.Model(&models.MorningRoutine{}).
		Where("user_id = ? AND date BETWEEN ? AND ?", userID, weekStart, weekEnd).
		Count(&routinesCount)

	// Calculate completion rate (rough estimate)
	if routinesCount > 0 {
		report.MorningRoutineCompletionRate = float64(completedRoutines) / float64(routinesCount) * 100
	}

	// Get goals progress
	var activeGoals, completedGoals int64
	s.db.Model(&models.ActivityTarget{}).
		Where("user_id = ? AND status = ?", userID, "active").
		Count(&activeGoals)
	s.db.Model(&models.ActivityTarget{}).
		Where("user_id = ? AND status = ? AND updated_at BETWEEN ? AND ?", userID, "completed", weekStart, weekEnd).
		Count(&completedGoals)

	report.TotalGoals = int(activeGoals)
	report.CompletedGoals = int(completedGoals)

	// Generate summary
	report.Summary = fmt.Sprintf("Week of %s: %d calories consumed, %d meals logged, %.1f%% morning routine completion",
		weekStart.Format("Jan 02"), report.TotalCalories, report.FoodLogsCount, report.MorningRoutineCompletionRate)

	return report, nil
}

// GetMonthlyAnalytics returns aggregated monthly data
func (s *AnalyticsService) GetMonthlyAnalytics(userID int64, year int, month time.Month) (map[string]interface{}, error) {
	monthStart := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	monthEnd := monthStart.AddDate(0, 1, -1)

	data := map[string]interface{}{}

	// Total calories
	var totalCalories int64
	s.db.Model(&models.FoodLog{}).
		Where("user_id = ? AND date BETWEEN ? AND ?", userID, monthStart, monthEnd).
		Select("COALESCE(SUM(calories), 0)").
		Row().
		Scan(&totalCalories)
	data["total_calories"] = totalCalories

	// Average daily intake
	days := monthEnd.Day()
	if days > 0 {
		data["avg_daily_calories"] = float64(totalCalories) / float64(days)
	}

	// Food logs count
	var logsCount int64
	s.db.Model(&models.FoodLog{}).
		Where("user_id = ? AND date BETWEEN ? AND ?", userID, monthStart, monthEnd).
		Count(&logsCount)
	data["food_logs_count"] = logsCount

	// Courses progress
	var coursesHours float64
	// This would require calculating hours from courses table
	data["courses_hours"] = coursesHours

	// Goals completion
	var goalsCompleted int64
	s.db.Model(&models.ActivityTarget{}).
		Where("user_id = ? AND status = ? AND updated_at BETWEEN ? AND ?", userID, "completed", monthStart, monthEnd).
		Count(&goalsCompleted)
	data["goals_completed"] = goalsCompleted

	// Job applications progress
	var applicationsByStatus map[string]int64
	applicationsByStatus = make(map[string]int64)
	var statuses []string
	s.db.Model(&models.JobApplication{}).
		Where("user_id = ? AND created_at BETWEEN ? AND ?", userID, monthStart, monthEnd).
		Distinct("status").
		Pluck("status", &statuses)

	for _, status := range statuses {
		var count int64
		s.db.Model(&models.JobApplication{}).
			Where("user_id = ? AND status = ? AND created_at BETWEEN ? AND ?", userID, status, monthStart, monthEnd).
			Count(&count)
		applicationsByStatus[status] = count
	}
	data["job_applications"] = applicationsByStatus

	return data, nil
}

// CalculateStreaks updates habit streaks for a user
func (s *AnalyticsService) CalculateStreaks(userID int64) error {
	habits := []string{"Morning Routine", "Food Log", "Goals Progress"}

	for _, habitName := range habits {
		streak := &models.HabitStreak{}
		s.db.Where("user_id = ? AND habit_name = ?", userID, habitName).First(streak)

		if streak.ID == 0 {
			// New streak
			streak = &models.HabitStreak{
				UserID:    userID,
				HabitName: habitName,
			}
		}

		// Calculate consecutive days completed
		currentStreak := s.calculateConsecutiveDays(userID, habitName)
		bestStreak := streak.BestStreak
		if currentStreak > bestStreak {
			bestStreak = currentStreak
		}

		streak.CurrentStreak = currentStreak
		streak.BestStreak = bestStreak
		streak.UpdatedAt = time.Now()

		if currentStreak > 0 {
			now := time.Now()
			streak.LastCompleted = &now
		}

		s.db.Save(streak)
	}

	return nil
}

// calculateConsecutiveDays counts consecutive days for a habit
func (s *AnalyticsService) calculateConsecutiveDays(userID int64, habitName string) int {
	today := time.Now().Truncate(24 * time.Hour)
	streak := 0

	for i := 0; i < 365; i++ {
		checkDate := today.AddDate(0, 0, -i)

		// Check if user completed this habit on this date
		var count int64
		switch habitName {
		case "Food Log":
			s.db.Model(&models.FoodLog{}).
				Where("user_id = ? AND DATE(date) = ?", userID, checkDate.Format("2006-01-02")).
				Count(&count)
		case "Morning Routine":
			s.db.Model(&models.MorningRoutine{}).
				Where("user_id = ? AND DATE(date) = ?", userID, checkDate.Format("2006-01-02")).
				Count(&count)
		}

		if count > 0 {
			streak++
		} else {
			break
		}
	}

	return streak
}

// GenerateWeeklyReport creates a weekly report and stores it
func (s *AnalyticsService) GenerateWeeklyReport(userID int64) error {
	now := time.Now()
	weekStart := now.AddDate(0, 0, -int(now.Weekday()))

	report, err := s.GetWeeklyStats(userID, weekStart)
	if err != nil {
		return err
	}

	report.CreatedAt = time.Now()
	return s.db.Create(report).Error
}

// CacheMetric stores a calculated metric in cache
func (s *AnalyticsService) CacheMetric(userID int64, metricName string, value interface{}, expiresIn time.Duration) error {
	cache := &models.AnalyticsCache{
		UserID:     userID,
		MetricName: metricName,
		PeriodType: "daily",
		CachedAt:   time.Now(),
	}

	if expiresIn > 0 {
		expiresAt := time.Now().Add(expiresIn)
		cache.ExpiresAt = &expiresAt
	}

	// Convert value to JSON bytes
	jsonValue, err := datatypes.JSON(fmt.Sprintf("%v", value)).MarshalJSON()
	if err != nil {
		return err
	}
	cache.MetricValue = jsonValue

	return s.db.Create(cache).Error
}

// GetCachedMetric retrieves a cached metric if not expired
func (s *AnalyticsService) GetCachedMetric(userID int64, metricName string) (interface{}, error) {
	cache := &models.AnalyticsCache{}
	result := s.db.Where("user_id = ? AND metric_name = ? AND (expires_at IS NULL OR expires_at > ?)",
		userID, metricName, time.Now()).First(cache)

	if result.RowsAffected == 0 {
		return nil, fmt.Errorf("cache not found or expired")
	}

	return cache.MetricValue, nil
}

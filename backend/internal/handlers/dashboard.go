package handlers

import (
	"net/http"
	"time"

	"activity-tracker/internal/db"
	"activity-tracker/internal/models"

	"github.com/gin-gonic/gin"
)

type DashboardSummary struct {
	TodayCalories  int                     `json:"today_calories"`
	CalorieGoal    int                     `json:"calorie_goal"`
	WaterIntake    int                     `json:"water_intake"`
	WaterGoal      int                     `json:"water_goal"`
	ActiveTargets  []models.ActivityTarget `json:"active_targets"`
	HabitSummary   []HabitStatus           `json:"habit_summary"`
	SleepHours     float64                 `json:"sleep_hours"`
	ActiveCourses  int                     `json:"active_courses"`
	JobsPending    int                     `json:"jobs_pending"`
}

type HabitStatus struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
	Streak    int    `json:"streak"`
}

func GetDashboardSummary(c *gin.Context) {
	userID := c.GetInt64("user_id")
	today := time.Now().Truncate(24 * time.Hour)

	var summary DashboardSummary

	// 1. Calories today
	var calorieSum struct{ Total int }
	db.DB.Model(&models.FoodLog{}).
		Select("SUM(calories) as total").
		Where("user_id = ? AND date = ?", userID, today).
		Scan(&calorieSum)
	summary.TodayCalories = calorieSum.Total
	summary.CalorieGoal = 2500 // Default or fetch from user settings if available

	// 2. Water today
	var waterSum struct{ Total int }
	db.DB.Model(&models.WaterLog{}).
		Select("SUM(amount_ml) as total").
		Where("user_id = ? AND date = ?", userID, today).
		Scan(&waterSum)
	summary.WaterIntake = waterSum.Total

	var waterGoal models.WaterGoal
	if db.DB.Where("user_id = ?", userID).First(&waterGoal).RowsAffected > 0 {
		summary.WaterGoal = waterGoal.DailyGoalML
	} else {
		summary.WaterGoal = 2500
	}

	// 3. Active Targets
	db.DB.Where("user_id = ? AND status = ?", userID, "active").Find(&summary.ActiveTargets)

	// 4. Habits
	var habits []models.Habit
	db.DB.Where("user_id = ? AND is_active = ?", userID, true).Find(&habits)
	for _, h := range habits {
		var log models.HabitLog
		completed := db.DB.Where("habit_id = ? AND date = ? AND completed = ?", h.ID, today, true).First(&log).RowsAffected > 0
		
		// Simple streak calc
		var logs []models.HabitLog
		db.DB.Where("habit_id = ? AND completed = ?", h.ID, true).Order("date desc").Find(&logs)
		streak := 0
		if len(logs) > 0 {
			streak = 1 // Start with 1 if there are any logs
			for i := 1; i < len(logs); i++ {
				if logs[i-1].Date.Sub(logs[i].Date).Hours() <= 24 {
					streak++
				} else {
					break
				}
			}
		}

		summary.HabitSummary = append(summary.HabitSummary, HabitStatus{
			ID:        h.ID,
			Title:     h.Title,
			Completed: completed,
			Streak:    streak,
		})
	}

	// 5. Sleep (last night)
	var sleep models.SleepLog
	if db.DB.Where("user_id = ? AND date = ?", userID, today.AddDate(0, 0, -1)).First(&sleep).RowsAffected > 0 {
		summary.SleepHours = float64(sleep.DurationMinutes) / 60.0
	}

	// 6. Courses
	var courseCount int64
	db.DB.Model(&models.Course{}).Where("user_id = ? AND status = ?", userID, "enrolled").Count(&courseCount)
	summary.ActiveCourses = int(courseCount)

	// 7. Jobs
	var jobCount int64
	db.DB.Model(&models.JobApplication{}).Where("user_id = ? AND status = ?", userID, "applied").Count(&jobCount)
	summary.JobsPending = int(jobCount)

	c.JSON(http.StatusOK, summary)
}

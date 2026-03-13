package handlers

import (
	"net/http"
	"strconv"
	"time"

	"activity-tracker/internal/db"
	"activity-tracker/internal/models"

	"github.com/gin-gonic/gin"
)

type HabitRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Frequency   string `json:"frequency"`
	TargetDays  int    `json:"target_days"`
	Color       string `json:"color"`
	Icon        string `json:"icon"`
}

func CreateHabit(c *gin.Context) {
	var req HabitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetInt64("user_id")

	habit := models.Habit{
		UserID:      userID,
		Title:       req.Title,
		Description: req.Description,
		Category:    req.Category,
		Frequency:   req.Frequency,
		TargetDays:  req.TargetDays,
		Color:       req.Color,
		Icon:        req.Icon,
		IsActive:    true,
	}

	if result := db.DB.Create(&habit); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create habit"})
		return
	}

	c.JSON(http.StatusCreated, habit)
}

func GetHabits(c *gin.Context) {
	userID := c.GetInt64("user_id")
	var habits []models.Habit
	db.DB.Where("user_id = ? AND is_active = ?", userID, true).Find(&habits)
	c.JSON(http.StatusOK, habits)
}

func UpdateHabit(c *gin.Context) {
	userID := c.GetInt64("user_id")
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	var habit models.Habit
	if result := db.DB.Where("id = ? AND user_id = ?", id, userID).First(&habit); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "habit not found"})
		return
	}

	var req HabitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	habit.Title = req.Title
	habit.Description = req.Description
	habit.Category = req.Category
	habit.Frequency = req.Frequency
	habit.TargetDays = req.TargetDays
	habit.Color = req.Color
	habit.Icon = req.Icon

	db.DB.Save(&habit)
	c.JSON(http.StatusOK, habit)
}

func DeleteHabit(c *gin.Context) {
	userID := c.GetInt64("user_id")
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	var habit models.Habit
	if result := db.DB.Where("id = ? AND user_id = ?", id, userID).First(&habit); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "habit not found"})
		return
	}

	// Soft delete by setting is_active to false
	habit.IsActive = false
	db.DB.Save(&habit)

	c.JSON(http.StatusOK, gin.H{"message": "deleted successfully"})
}

func LogHabit(c *gin.Context) {
	userID := c.GetInt64("user_id")
	habitID, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	var req struct {
		Date      string `json:"date" binding:"required"`
		Completed bool   `json:"completed"`
		Notes     string `json:"notes"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	dateTime, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format"})
		return
	}

	habitLog := models.HabitLog{
		HabitID:   habitID,
		UserID:    userID,
		Date:      dateTime,
		Completed: req.Completed,
		Notes:     req.Notes,
	}

	// Upsert log
	if result := db.DB.Where("habit_id = ? AND date = ?", habitID, dateTime).First(&models.HabitLog{}); result.RowsAffected > 0 {
		db.DB.Model(&models.HabitLog{}).Where("habit_id = ? AND date = ?", habitID, dateTime).Updates(habitLog)
	} else {
		db.DB.Create(&habitLog)
	}

	c.JSON(http.StatusOK, habitLog)
}

func GetHabitStreak(c *gin.Context) {
	userID := c.GetInt64("user_id")
	habitID, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	var logs []models.HabitLog
	db.DB.Where("habit_id = ? AND user_id = ? AND completed = ?", habitID, userID, true).Order("date desc").Find(&logs)

	streak := 0
	if len(logs) > 0 {
		currentDate := time.Now().Truncate(24 * time.Hour)
		lastLogDate := logs[0].Date.Truncate(24 * time.Hour)

		// Check if the streak is still active (today or yesterday)
		if lastLogDate.Equal(currentDate) || lastLogDate.Equal(currentDate.AddDate(0, 0, -1)) {
			streak = 1
			for i := 1; i < len(logs); i++ {
				diff := logs[i-1].Date.Sub(logs[i].Date).Hours()
				if diff <= 24 {
					streak++
				} else {
					break
				}
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{"streak": streak})
}

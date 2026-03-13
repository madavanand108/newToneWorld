package handlers

import (
	"net/http"
	"time"

	"activity-tracker/internal/db"
	"activity-tracker/internal/models"

	"github.com/gin-gonic/gin"
)

type SleepLogRequest struct {
	Date      string `json:"date" binding:"required"`
	SleepTime string `json:"sleep_time" binding:"required"`
	WakeTime  string `json:"wake_time" binding:"required"`
	Quality   int    `json:"quality" binding:"required"`
	Notes     string `json:"notes"`
}

func LogSleep(c *gin.Context) {
	var req SleepLogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetInt64("user_id")

	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format"})
		return
	}

	sleepTime, err := time.Parse(time.RFC3339, req.SleepTime)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid sleep_time format (use RFC3339)"})
		return
	}

	wakeTime, err := time.Parse(time.RFC3339, req.WakeTime)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid wake_time format (use RFC3339)"})
		return
	}

	duration := int(wakeTime.Sub(sleepTime).Minutes())

	sleepLog := models.SleepLog{
		UserID:          userID,
		Date:            date,
		SleepTime:       sleepTime,
		WakeTime:        wakeTime,
		DurationMinutes: duration,
		Quality:         req.Quality,
		Notes:           req.Notes,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	// Upsert sleep log
	var existing models.SleepLog
	if result := db.DB.Where("user_id = ? AND date = ?", userID, date).First(&existing); result.RowsAffected > 0 {
		db.DB.Model(&existing).Updates(sleepLog)
		sleepLog.ID = existing.ID
	} else {
		db.DB.Create(&sleepLog)
	}

	c.JSON(http.StatusCreated, sleepLog)
}

func GetSleepLogs(c *gin.Context) {
	userID := c.GetInt64("user_id")
	var logs []models.SleepLog
	db.DB.Where("user_id = ?", userID).Order("date desc").Limit(30).Find(&logs)
	c.JSON(http.StatusOK, logs)
}

package handlers

import (
	"net/http"
	"time"

	"activity-tracker/internal/db"
	"activity-tracker/internal/models"

	"github.com/gin-gonic/gin"
)

type WaterLogRequest struct {
	AmountML int    `json:"amount_ml" binding:"required"`
	Date     string `json:"date" binding:"required"`
}

func LogWater(c *gin.Context) {
	var req WaterLogRequest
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

	waterLog := models.WaterLog{
		UserID:    userID,
		Date:      date,
		AmountML:  req.AmountML,
		LoggedAt:  time.Now(),
		CreatedAt: time.Now(),
	}

	if result := db.DB.Create(&waterLog); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to log water"})
		return
	}

	c.JSON(http.StatusCreated, waterLog)
}

func GetWaterLogs(c *gin.Context) {
	userID := c.GetInt64("user_id")
	dateStr := c.Query("date")

	var logs []models.WaterLog
	query := db.DB.Where("user_id = ?", userID)

	if dateStr != "" {
		date, _ := time.Parse("2006-01-02", dateStr)
		query = query.Where("date = ?", date)
	}

	query.Find(&logs)
	c.JSON(http.StatusOK, logs)
}

func UpdateWaterGoal(c *gin.Context) {
	userID := c.GetInt64("user_id")
	var req struct {
		DailyGoalML int `json:"daily_goal_ml" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var goal models.WaterGoal
	if result := db.DB.Where("user_id = ?", userID).First(&goal); result.RowsAffected > 0 {
		goal.DailyGoalML = req.DailyGoalML
		goal.UpdatedAt = time.Now()
		db.DB.Save(&goal)
	} else {
		goal = models.WaterGoal{
			UserID:      userID,
			DailyGoalML: req.DailyGoalML,
			UpdatedAt:   time.Now(),
		}
		db.DB.Create(&goal)
	}

	c.JSON(http.StatusOK, goal)
}

func GetWaterGoal(c *gin.Context) {
	userID := c.GetInt64("user_id")
	var goal models.WaterGoal
	if result := db.DB.Where("user_id = ?", userID).First(&goal); result.RowsAffected == 0 {
		goal = models.WaterGoal{UserID: userID, DailyGoalML: 2500}
	}
	c.JSON(http.StatusOK, goal)
}

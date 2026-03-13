package handlers

import (
	"net/http"
	"strconv"
	"time"

	"activity-tracker/internal/db"
	"activity-tracker/internal/models"

	"github.com/gin-gonic/gin"
)

type FoodLogRequest struct {
	Date     string  `json:"date" binding:"required"`
	Meal     string  `json:"meal" binding:"required"`
	FoodItem string  `json:"food_item" binding:"required"`
	Calories int     `json:"calories" binding:"required"`
	Protein  float64 `json:"protein"`
	Carbs    float64 `json:"carbs"`
	Fat      float64 `json:"fat"`
}

func CreateFoodLog(c *gin.Context) {
	var req FoodLogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetInt64("user_id")

	dateTime, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format (use YYYY-MM-DD)"})
		return
	}

	foodLog := models.FoodLog{
		UserID:   userID,
		Date:     dateTime,
		Meal:     req.Meal,
		FoodItem: req.FoodItem,
		Calories: req.Calories,
		Protein:  req.Protein,
		Carbs:    req.Carbs,
		Fat:      req.Fat,
	}

	if result := db.DB.Create(&foodLog); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create food log"})
		return
	}

	syncEntry := models.SyncQueue{
		UserID:    userID,
		TableName: "food_logs",
		Action:    "create",
		RecordID:  int64(foodLog.ID),
	}
	db.DB.Create(&syncEntry)

	c.JSON(http.StatusCreated, foodLog)
}

func GetFoodLogs(c *gin.Context) {
	userID := c.GetInt64("user_id")
	dateStr := c.Query("date")

	var logs []models.FoodLog
	query := db.DB.Where("user_id = ?", userID)

	if dateStr != "" {
		dateTime, _ := time.Parse("2006-01-02", dateStr)
		query = query.Where("DATE(date) = ?", dateTime)
	}

	query.Find(&logs)

	c.JSON(http.StatusOK, logs)
}

func UpdateFoodLog(c *gin.Context) {
	userID := c.GetInt64("user_id")
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	var foodLog models.FoodLog
	if result := db.DB.Where("id = ? AND user_id = ?", id, userID).First(&foodLog); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "food log not found"})
		return
	}

	var req FoodLogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	dateTime, _ := time.Parse("2006-01-02", req.Date)
	foodLog.Date = dateTime
	foodLog.Meal = req.Meal
	foodLog.FoodItem = req.FoodItem
	foodLog.Calories = req.Calories
	foodLog.Protein = req.Protein
	foodLog.Carbs = req.Carbs
	foodLog.Fat = req.Fat

	db.DB.Save(&foodLog)

	syncEntry := models.SyncQueue{
		UserID:    userID,
		TableName: "food_logs",
		Action:    "update",
		RecordID:  id,
	}
	db.DB.Create(&syncEntry)

	c.JSON(http.StatusOK, foodLog)
}

func DeleteFoodLog(c *gin.Context) {
	userID := c.GetInt64("user_id")
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	var foodLog models.FoodLog
	if result := db.DB.Where("id = ? AND user_id = ?", id, userID).First(&foodLog); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "food log not found"})
		return
	}

	db.DB.Delete(&foodLog)

	syncEntry := models.SyncQueue{
		UserID:    userID,
		TableName: "food_logs",
		Action:    "delete",
		RecordID:  id,
	}
	db.DB.Create(&syncEntry)

	c.JSON(http.StatusOK, gin.H{"message": "deleted successfully"})
}

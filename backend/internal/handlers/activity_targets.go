package handlers

import (
	"net/http"
	"strconv"
	"time"

	"activity-tracker/internal/db"
	"activity-tracker/internal/models"

	"github.com/gin-gonic/gin"
)

type ActivityTargetRequest struct {
	Title     string `json:"title" binding:"required"`
	Category  string `json:"category" binding:"required"` // health, fitness, learning, work
	Goal      int    `json:"goal" binding:"required"`
	Unit      string `json:"unit" binding:"required"` // steps, miles, hours, pages
	Frequency string `json:"frequency"`               // daily, weekly, monthly
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
}

func CreateActivityTarget(c *gin.Context) {
	var req ActivityTargetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetInt64("user_id")

	var startDate, endDate *time.Time
	if req.StartDate != "" {
		if d, err := time.Parse("2006-01-02", req.StartDate); err == nil {
			startDate = &d
		}
	}
	if req.EndDate != "" {
		if d, err := time.Parse("2006-01-02", req.EndDate); err == nil {
			endDate = &d
		}
	}

	target := models.ActivityTarget{
		UserID:    userID,
		Title:     req.Title,
		Category:  req.Category,
		Goal:      req.Goal,
		Current:   0,
		Unit:      req.Unit,
		Frequency: req.Frequency,
		Status:    "active",
		StartDate: startDate,
		EndDate:   endDate,
	}

	if result := db.DB.Create(&target); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create target"})
		return
	}

	// Add to sync queue
	syncEntry := models.SyncQueue{
		UserID:    userID,
		TableName: "activity_targets",
		Action:    "create",
		RecordID:  int64(target.ID),
	}
	db.DB.Create(&syncEntry)

	c.JSON(http.StatusCreated, target)
}

func GetActivityTargets(c *gin.Context) {
	userID := c.GetInt64("user_id")
	category := c.Query("category")

	var targets []models.ActivityTarget
	query := db.DB.Where("user_id = ?", userID)

	if category != "" {
		query = query.Where("category = ?", category)
	}

	query.Order("created_at DESC").Find(&targets)

	c.JSON(http.StatusOK, targets)
}

func UpdateActivityTarget(c *gin.Context) {
	userID := c.GetInt64("user_id")
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	var target models.ActivityTarget
	if result := db.DB.Where("id = ? AND user_id = ?", id, userID).First(&target); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "target not found"})
		return
	}

	var req ActivityTargetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	target.Title = req.Title
	target.Category = req.Category
	target.Goal = req.Goal
	target.Unit = req.Unit
	target.Frequency = req.Frequency

	// Calculate progress percentage
	if target.Goal > 0 {
		progress := (target.Current * 100) / target.Goal
		if progress >= 100 {
			target.Status = "completed"
		}
	}

	db.DB.Save(&target)

	// Add to sync queue
	syncEntry := models.SyncQueue{
		UserID:    userID,
		TableName: "activity_targets",
		Action:    "update",
		RecordID:  id,
	}
	db.DB.Create(&syncEntry)

	c.JSON(http.StatusOK, target)
}

func UpdateActivityProgress(c *gin.Context) {
	userID := c.GetInt64("user_id")
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	var target models.ActivityTarget
	if result := db.DB.Where("id = ? AND user_id = ?", id, userID).First(&target); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "target not found"})
		return
	}

	var req struct {
		Current int `json:"current" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	target.Current = req.Current

	// Check if completed
	if target.Current >= target.Goal {
		target.Status = "completed"
	}

	db.DB.Save(&target)

	// Add to sync queue
	syncEntry := models.SyncQueue{
		UserID:    userID,
		TableName: "activity_targets",
		Action:    "update",
		RecordID:  id,
	}
	db.DB.Create(&syncEntry)

	c.JSON(http.StatusOK, target)
}

func DeleteActivityTarget(c *gin.Context) {
	userID := c.GetInt64("user_id")
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	var target models.ActivityTarget
	if result := db.DB.Where("id = ? AND user_id = ?", id, userID).First(&target); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "target not found"})
		return
	}

	db.DB.Delete(&target)

	// Add to sync queue
	syncEntry := models.SyncQueue{
		UserID:    userID,
		TableName: "activity_targets",
		Action:    "delete",
		RecordID:  id,
	}
	db.DB.Create(&syncEntry)

	c.JSON(http.StatusOK, gin.H{"message": "deleted successfully"})
}

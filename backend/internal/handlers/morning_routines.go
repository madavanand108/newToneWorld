package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"activity-tracker/internal/db"
	"activity-tracker/internal/models"

	"github.com/gin-gonic/gin"
)

type TaskItem struct {
	Name      string `json:"name"`
	Completed bool   `json:"completed"`
	Time      string `json:"time,omitempty"` // HH:MM
}

type MorningRoutineRequest struct {
	Date  string     `json:"date" binding:"required"` // YYYY-MM-DD
	Tasks []TaskItem `json:"tasks" binding:"required"`
	Notes string     `json:"notes"`
}

func CreateMorningRoutine(c *gin.Context) {
	var req MorningRoutineRequest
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

	tasksJSON, _ := json.Marshal(req.Tasks)

	routine := models.MorningRoutine{
		UserID: userID,
		Date:   dateTime,
		Tasks:  tasksJSON,
		Notes:  req.Notes,
	}

	if result := db.DB.Create(&routine); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create routine"})
		return
	}

	// Add to sync queue
	syncEntry := models.SyncQueue{
		UserID:    userID,
		TableName: "morning_routines",
		Action:    "create",
		RecordID:  int64(routine.ID),
	}
	db.DB.Create(&syncEntry)

	c.JSON(http.StatusCreated, routine)
}

func GetMorningRoutines(c *gin.Context) {
	userID := c.GetInt64("user_id")
	dateStr := c.Query("date") // YYYY-MM-DD

	var routines []models.MorningRoutine
	query := db.DB.Where("user_id = ?", userID)

	if dateStr != "" {
		dateTime, _ := time.Parse("2006-01-02", dateStr)
		query = query.Where("DATE(date) = ?", dateTime)
	}

	query.Order("date DESC").Find(&routines)

	c.JSON(http.StatusOK, routines)
}

func UpdateMorningRoutine(c *gin.Context) {
	userID := c.GetInt64("user_id")
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	var routine models.MorningRoutine
	if result := db.DB.Where("id = ? AND user_id = ?", id, userID).First(&routine); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "routine not found"})
		return
	}

	var req MorningRoutineRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	dateTime, _ := time.Parse("2006-01-02", req.Date)
	tasksJSON, _ := json.Marshal(req.Tasks)

	routine.Date = dateTime
	routine.Tasks = tasksJSON
	routine.Notes = req.Notes

	db.DB.Save(&routine)

	// Add to sync queue
	syncEntry := models.SyncQueue{
		UserID:    userID,
		TableName: "morning_routines",
		Action:    "update",
		RecordID:  id,
	}
	db.DB.Create(&syncEntry)

	c.JSON(http.StatusOK, routine)
}

func DeleteMorningRoutine(c *gin.Context) {
	userID := c.GetInt64("user_id")
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	var routine models.MorningRoutine
	if result := db.DB.Where("id = ? AND user_id = ?", id, userID).First(&routine); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "routine not found"})
		return
	}

	db.DB.Delete(&routine)

	// Add to sync queue
	syncEntry := models.SyncQueue{
		UserID:    userID,
		TableName: "morning_routines",
		Action:    "delete",
		RecordID:  id,
	}
	db.DB.Create(&syncEntry)

	c.JSON(http.StatusOK, gin.H{"message": "deleted successfully"})
}

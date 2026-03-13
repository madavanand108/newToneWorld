package handlers

import (
	"net/http"
	"strconv"
	"time"

	"activity-tracker/internal/db"
	"activity-tracker/internal/models"

	"github.com/gin-gonic/gin"
)

type CourseRequest struct {
	Title            string `json:"title" binding:"required"`
	Platform         string `json:"platform" binding:"required"` // Coursera, Udemy, etc
	Status           string `json:"status"`                      // enrolled, in_progress, completed
	TotalLessons     int    `json:"total_lessons" binding:"required"`
	CompletedLessons int    `json:"completed_lessons"`
	Notes            string `json:"notes"`
}

func CreateCourse(c *gin.Context) {
	var req CourseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetInt64("user_id")

	course := models.Course{
		UserID:           userID,
		Title:            req.Title,
		Platform:         req.Platform,
		Status:           "enrolled",
		Progress:         0,
		TotalLessons:     req.TotalLessons,
		CompletedLessons: req.CompletedLessons,
		Notes:            req.Notes,
		EnrolledAt:       time.Now(),
	}

	if result := db.DB.Create(&course); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create course"})
		return
	}

	// Add to sync queue
	syncEntry := models.SyncQueue{
		UserID:    userID,
		TableName: "courses",
		Action:    "create",
		RecordID:  int64(course.ID),
	}
	db.DB.Create(&syncEntry)

	c.JSON(http.StatusCreated, course)
}

func GetCourses(c *gin.Context) {
	userID := c.GetInt64("user_id")
	status := c.Query("status")

	var courses []models.Course
	query := db.DB.Where("user_id = ?", userID)

	if status != "" {
		query = query.Where("status = ?", status)
	}

	query.Order("enrolled_at DESC").Find(&courses)

	c.JSON(http.StatusOK, courses)
}

func UpdateCourseProgress(c *gin.Context) {
	userID := c.GetInt64("user_id")
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	var course models.Course
	if result := db.DB.Where("id = ? AND user_id = ?", id, userID).First(&course); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "course not found"})
		return
	}

	var req struct {
		CompletedLessons int `json:"completed_lessons" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	course.CompletedLessons = req.CompletedLessons

	// Calculate progress percentage
	if course.TotalLessons > 0 {
		course.Progress = (req.CompletedLessons * 100) / course.TotalLessons

		if course.Progress >= 100 {
			course.Status = "completed"
			now := time.Now()
			course.CompletedAt = &now
		} else if course.CompletedLessons > 0 {
			course.Status = "in_progress"
		}
	}

	db.DB.Save(&course)

	// Add to sync queue
	syncEntry := models.SyncQueue{
		UserID:    userID,
		TableName: "courses",
		Action:    "update",
		RecordID:  id,
	}
	db.DB.Create(&syncEntry)

	c.JSON(http.StatusOK, course)
}

func UpdateCourse(c *gin.Context) {
	userID := c.GetInt64("user_id")
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	var course models.Course
	if result := db.DB.Where("id = ? AND user_id = ?", id, userID).First(&course); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "course not found"})
		return
	}

	var req CourseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	course.Title = req.Title
	course.Platform = req.Platform
	course.Status = req.Status
	course.TotalLessons = req.TotalLessons
	course.CompletedLessons = req.CompletedLessons
	course.Notes = req.Notes

	db.DB.Save(&course)

	// Add to sync queue
	syncEntry := models.SyncQueue{
		UserID:    userID,
		TableName: "courses",
		Action:    "update",
		RecordID:  id,
	}
	db.DB.Create(&syncEntry)

	c.JSON(http.StatusOK, course)
}

func DeleteCourse(c *gin.Context) {
	userID := c.GetInt64("user_id")
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	var course models.Course
	if result := db.DB.Where("id = ? AND user_id = ?", id, userID).First(&course); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "course not found"})
		return
	}

	db.DB.Delete(&course)

	// Add to sync queue
	syncEntry := models.SyncQueue{
		UserID:    userID,
		TableName: "courses",
		Action:    "delete",
		RecordID:  id,
	}
	db.DB.Create(&syncEntry)

	c.JSON(http.StatusOK, gin.H{"message": "deleted successfully"})
}

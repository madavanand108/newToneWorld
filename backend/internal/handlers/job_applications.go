package handlers

import (
	"net/http"
	"strconv"
	"time"

	"activity-tracker/internal/db"
	"activity-tracker/internal/models"

	"github.com/gin-gonic/gin"
)

type JobApplicationRequest struct {
	CompanyName string `json:"company_name" binding:"required"`
	JobTitle    string `json:"job_title" binding:"required"`
	Status      string `json:"status"` // applied, interviewed, offer, rejected
	Notes       string `json:"notes"`
}

func CreateJobApplication(c *gin.Context) {
	var req JobApplicationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetInt64("user_id")

	job := models.JobApplication{
		UserID:      userID,
		CompanyName: req.CompanyName,
		JobTitle:    req.JobTitle,
		Status:      "applied",
		Notes:       req.Notes,
		AppliedAt:   time.Now(),
	}

	if result := db.DB.Create(&job); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create job application"})
		return
	}

	// Add to sync queue (cloud-only, so sync immediately)
	syncEntry := models.SyncQueue{
		UserID:    userID,
		TableName: "job_applications",
		Action:    "create",
		RecordID:  int64(job.ID),
	}
	db.DB.Create(&syncEntry)

	c.JSON(http.StatusCreated, job)
}

func GetJobApplications(c *gin.Context) {
	userID := c.GetInt64("user_id")
	status := c.Query("status")

	var jobs []models.JobApplication
	query := db.DB.Where("user_id = ?", userID)

	if status != "" {
		query = query.Where("status = ?", status)
	}

	query.Order("applied_at DESC").Find(&jobs)

	c.JSON(http.StatusOK, jobs)
}

func UpdateJobApplication(c *gin.Context) {
	userID := c.GetInt64("user_id")
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	var job models.JobApplication
	if result := db.DB.Where("id = ? AND user_id = ?", id, userID).First(&job); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "job application not found"})
		return
	}

	var req JobApplicationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	job.CompanyName = req.CompanyName
	job.JobTitle = req.JobTitle
	job.Status = req.Status
	job.Notes = req.Notes

	db.DB.Save(&job)

	// Add to sync queue
	syncEntry := models.SyncQueue{
		UserID:    userID,
		TableName: "job_applications",
		Action:    "update",
		RecordID:  id,
	}
	db.DB.Create(&syncEntry)

	c.JSON(http.StatusOK, job)
}

func DeleteJobApplication(c *gin.Context) {
	userID := c.GetInt64("user_id")
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	var job models.JobApplication
	if result := db.DB.Where("id = ? AND user_id = ?", id, userID).First(&job); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "job application not found"})
		return
	}

	db.DB.Delete(&job)

	// Add to sync queue
	syncEntry := models.SyncQueue{
		UserID:    userID,
		TableName: "job_applications",
		Action:    "delete",
		RecordID:  id,
	}
	db.DB.Create(&syncEntry)

	c.JSON(http.StatusOK, gin.H{"message": "deleted successfully"})
}

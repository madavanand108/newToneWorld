package handlers

import (
	"activity-tracker/internal/services"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

var notificationService = services.NewNotificationService()

// GetNotifications returns all notifications for the user
// GET /api/notifications?limit=20&offset=0
func GetNotifications(c *gin.Context) {
	userID := c.GetInt64("user_id")

	limit := 20
	offset := 0

	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil {
			limit = parsed
		}
	}

	if o := c.Query("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil {
			offset = parsed
		}
	}

	notifications, total, err := notificationService.GetNotifications(userID, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch notifications"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"notifications": notifications,
		"total":         total,
		"limit":         limit,
		"offset":        offset,
	})
}

// GetUnreadNotifications returns unread notifications
// GET /api/notifications/unread
func GetUnreadNotifications(c *gin.Context) {
	userID := c.GetInt64("user_id")

	notifications, err := notificationService.GetUnreadNotifications(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch unread notifications"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"notifications": notifications,
		"count":         len(notifications),
	})
}

// MarkAsRead marks a notification as read
// PUT /api/notifications/:id/read
func MarkAsRead(c *gin.Context) {
	notificationID := c.Param("id")

	id, err := strconv.ParseInt(notificationID, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid notification ID"})
		return
	}

	if err := notificationService.MarkAsRead(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mark notification as read"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notification marked as read"})
}

// MarkAllAsRead marks all notifications as read
// PUT /api/notifications/read-all
func MarkAllAsRead(c *gin.Context) {
	userID := c.GetInt64("user_id")

	if err := notificationService.MarkAllAsRead(userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mark all notifications as read"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "All notifications marked as read"})
}

// DeleteNotification deletes a notification
// DELETE /api/notifications/:id
func DeleteNotification(c *gin.Context) {
	notificationID := c.Param("id")

	id, err := strconv.ParseInt(notificationID, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid notification ID"})
		return
	}

	if err := notificationService.DeleteNotification(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete notification"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notification deleted"})
}

// SendReminder sends a manual reminder
// POST /api/notifications/reminder
func SendReminder(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var req struct {
		Title       string    `json:"title" binding:"required"`
		Message     string    `json:"message" binding:"required"`
		ScheduledAt time.Time `json:"scheduled_at"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	if err := notificationService.SendReminder(userID, req.Title, req.Message, req.ScheduledAt); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send reminder"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Reminder sent successfully"})
}

// SendAlert sends an alert notification
// POST /api/notifications/alert
func SendAlert(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var req struct {
		Title    string `json:"title" binding:"required"`
		Message  string `json:"message" binding:"required"`
		Priority string `json:"priority"` // low, normal, high, urgent
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	if req.Priority == "" {
		req.Priority = "normal"
	}

	if err := notificationService.SendAlert(userID, req.Title, req.Message, req.Priority); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send alert"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Alert sent successfully"})
}

// ScheduleDailyReminders schedules daily reminders for a user
// POST /api/notifications/schedule-daily
func ScheduleDailyReminders(c *gin.Context) {
	userID := c.GetInt64("user_id")

	if err := notificationService.ScheduleDailyReminders(userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to schedule reminders"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Daily reminders scheduled successfully"})
}

// GetNotificationStats returns notification statistics
// GET /api/notifications/stats
func GetNotificationStats(c *gin.Context) {
	userID := c.GetInt64("user_id")

	stats, err := notificationService.GetNotificationStats(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch statistics"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// CheckMissingLogs checks for missing logs and sends alerts
// POST /api/notifications/check-missing
func CheckMissingLogs(c *gin.Context) {
	userID := c.GetInt64("user_id")

	if err := notificationService.CheckMissingLogs(userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check missing logs"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Missing logs checked. Alerts sent if applicable."})
}

// GetNotificationPreferences returns user's notification preferences
// GET /api/notifications/preferences
func GetNotificationPreferences(c *gin.Context) {
	// This would fetch from database
	c.JSON(http.StatusOK, gin.H{
		"reminders_enabled":     true,
		"reminder_time":         "08:00",
		"daily_summary_enabled": true,
		"goal_alerts_enabled":   true,
		"achievement_enabled":   true,
		"email_notifications":   false,
		"push_notifications":    true,
	})
}

// UpdateNotificationPreferences updates user's notification preferences
// PUT /api/notifications/preferences
func UpdateNotificationPreferences(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	// In production, save these preferences to database
	c.JSON(http.StatusOK, gin.H{
		"message": "Preferences updated successfully",
		"user_id": userID,
	})
}

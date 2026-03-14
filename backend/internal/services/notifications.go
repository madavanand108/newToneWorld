package services

import (
	"vitality-pulse/internal/db"
	"vitality-pulse/internal/models"
	"vitality-pulse/internal/ws"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"gorm.io/gorm"
)

// NotificationService handles notifications
type NotificationService struct {
	db  *gorm.DB
	hub *ws.Hub
}

func (s *NotificationService) SetHub(h *ws.Hub) {
	s.hub = h
}

func NewNotificationService() *NotificationService {
	return &NotificationService{
		db: db.GetDB(),
	}
}

// CreateNotification creates a new notification
func (s *NotificationService) CreateNotification(notification *models.Notification) error {
	notification.CreatedAt = time.Now()
	err := s.db.Create(notification).Error
	if err == nil && s.hub != nil {
		// Broadcast new notification
		payload, _ := json.Marshal(notification)
		s.hub.BroadcastToUser(notification.UserID, payload)
	}
	return err
}

// SendReminder sends a scheduled reminder notification
func (s *NotificationService) SendReminder(userID int64, title, message string, scheduledTime time.Time) error {
	notification := &models.Notification{
		UserID:      userID,
		Title:       title,
		Message:     message,
		Type:        "reminder",
		Priority:    "normal",
		ScheduledAt: &scheduledTime,
		CreatedAt:   time.Now(),
	}
	return s.CreateNotification(notification)
}

// SendAlert sends an immediate alert notification
func (s *NotificationService) SendAlert(userID int64, title, message string, priority string) error {
	notification := &models.Notification{
		UserID:    userID,
		Title:     title,
		Message:   message,
		Type:      "alert",
		Priority:  priority,
		CreatedAt: time.Now(),
	}
	return s.CreateNotification(notification)
}

// SendAchievementNotification sends an achievement notification
func (s *NotificationService) SendAchievementNotification(userID int64, achievement string) error {
	return s.SendAlert(userID, "🎉 Achievement Unlocked!", achievement, "high")
}

// SendGoalNotification sends a goal-related notification
func (s *NotificationService) SendGoalNotification(userID int64, goalTitle string, message string) error {
	notification := &models.Notification{
		UserID:    userID,
		Title:     "Goal Update: " + goalTitle,
		Message:   message,
		Type:      "goal",
		Priority:  "normal",
		CreatedAt: time.Now(),
	}
	return s.CreateNotification(notification)
}

// GetUnreadNotifications retrieves unread notifications for a user
func (s *NotificationService) GetUnreadNotifications(userID int64) ([]models.Notification, error) {
	var notifications []models.Notification
	err := s.db.Where("user_id = ? AND is_read = ?", userID, false).
		Order("created_at DESC").
		Find(&notifications).Error
	return notifications, err
}

// GetNotifications retrieves notifications for a user with pagination
func (s *NotificationService) GetNotifications(userID int64, limit, offset int) ([]models.Notification, int64, error) {
	var notifications []models.Notification
	var total int64

	s.db.Model(&models.Notification{}).Where("user_id = ?", userID).Count(&total)
	err := s.db.Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&notifications).Error

	return notifications, total, err
}

// MarkAsRead marks a notification as read
func (s *NotificationService) MarkAsRead(notificationID int64) error {
	now := time.Now()
	return s.db.Model(&models.Notification{}).
		Where("id = ?", notificationID).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": now,
		}).Error
}

// MarkAllAsRead marks all notifications as read for a user
func (s *NotificationService) MarkAllAsRead(userID int64) error {
	now := time.Now()
	return s.db.Model(&models.Notification{}).
		Where("user_id = ? AND is_read = ?", userID, false).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": now,
		}).Error
}

// DeleteNotification deletes a notification
func (s *NotificationService) DeleteNotification(notificationID int64) error {
	return s.db.Delete(&models.Notification{}, notificationID).Error
}

// ScheduleDailyReminders schedules daily reminders for a user
func (s *NotificationService) ScheduleDailyReminders(userID int64) error {
	reminders := []struct {
		time    string
		title   string
		message string
	}{
		{"08:00", "Morning Routine", "Time to complete your morning routine!"},
		{"12:30", "Lunch Log", "Don't forget to log your lunch!"},
		{"19:30", "Dinner Log", "Time to log your dinner!"},
		{"21:00", "Daily Summary", "Review your activity for today"},
	}

	for _, reminder := range reminders {
		hour, minute := 8, 0 // Default morning
		fmt.Sscanf(reminder.time, "%d:%d", &hour, &minute)

		scheduledTime := time.Now().
			Add(time.Hour*time.Duration(hour) + time.Minute*time.Duration(minute)).
			Truncate(24 * time.Hour).
			Add(time.Hour*time.Duration(hour) + time.Minute*time.Duration(minute))

		if err := s.SendReminder(userID, reminder.title, reminder.message, scheduledTime); err != nil {
			log.Printf("Failed to schedule reminder: %v", err)
		}
	}

	return nil
}

// CheckMissingLogs checks if user missed logging and sends alerts
func (s *NotificationService) CheckMissingLogs(userID int64) error {
	today := time.Now().Format("2006-01-02")

	// Check for missing food logs
	var breakfastCount int64
	s.db.Model(&models.FoodLog{}).
		Where("user_id = ? AND DATE(date) = ? AND meal = ?", userID, today, "breakfast").
		Count(&breakfastCount)

	if breakfastCount == 0 {
		s.SendAlert(userID, "Missing Breakfast Log", "No breakfast was logged today.", "normal")
	}

	// Check for morning routine
	var morningRoutineCount int64
	s.db.Model(&models.MorningRoutine{}).
		Where("user_id = ? AND DATE(date) = ?", userID, today).
		Count(&morningRoutineCount)

	if morningRoutineCount == 0 {
		s.SendAlert(userID, "Morning Routine Not Completed", "Don't forget your morning routine!", "normal")
	}

	return nil
}

// SendStreakAlert sends alerts when streaks are broken
func (s *NotificationService) SendStreakAlert(userID int64, habitName string, streakDays int) error {
	message := fmt.Sprintf("You have a %d day streak for %s! Keep it up! 🔥", streakDays, habitName)
	return s.SendAchievementNotification(userID, message)
}

// SendGoalCompletionNotification sends alert when goal is completed
func (s *NotificationService) SendGoalCompletionNotification(userID int64, goalTitle string) error {
	message := fmt.Sprintf("Congratulations! You've completed your goal: %s", goalTitle)
	return s.SendAchievementNotification(userID, message)
}

// SendMacroNotification sends nutrition-related notifications
func (s *NotificationService) SendMacroNotification(userID int64, macro string, current, goal int) error {
	var priority string
	if float64(current)/float64(goal) > 1.1 {
		priority = "high"
	} else {
		priority = "normal"
	}

	message := fmt.Sprintf("%s intake: %dg / %dg", macro, current, goal)
	return s.SendAlert(userID, "Nutrition Update", message, priority)
}

// CleanupOldNotifications removes notifications older than 30 days
func (s *NotificationService) CleanupOldNotifications() error {
	thirtyDaysAgo := time.Now().AddDate(0, 0, -30)
	return s.db.Where("created_at < ?", thirtyDaysAgo).Delete(&models.Notification{}).Error
}

// GetNotificationStats returns notification statistics
func (s *NotificationService) GetNotificationStats(userID int64) (map[string]interface{}, error) {
	stats := map[string]interface{}{}

	var unreadCount int64
	s.db.Model(&models.Notification{}).Where("user_id = ? AND is_read = ?", userID, false).Count(&unreadCount)
	stats["unread_count"] = unreadCount

	var totalCount int64
	s.db.Model(&models.Notification{}).Where("user_id = ?", userID).Count(&totalCount)
	stats["total_count"] = totalCount

	// Count by type
	var notificationsByType []map[string]interface{}
	s.db.Model(&models.Notification{}).
		Where("user_id = ?", userID).
		Select("type, COUNT(*) as count").
		Group("type").
		Scan(&notificationsByType)
	stats["by_type"] = notificationsByType

	// Count by priority
	var notificationsByPriority []map[string]interface{}
	s.db.Model(&models.Notification{}).
		Where("user_id = ?", userID).
		Select("priority, COUNT(*) as count").
		Group("priority").
		Scan(&notificationsByPriority)
	stats["by_priority"] = notificationsByPriority

	return stats, nil
}

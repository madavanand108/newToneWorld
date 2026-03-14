package main

import (
	"log"

	"vitality-pulse/config"
	"vitality-pulse/internal/db"
	"vitality-pulse/internal/handlers"
	"vitality-pulse/internal/sync"
	"vitality-pulse/internal/ws"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if err := db.Init(cfg); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	if err := db.Migrate(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize WebSocket Hub
	hub := ws.NewHub()
	go hub.Run()
	handlers.SetGlobalHub(hub)

	router := gin.Default()

	auth := router.Group("/api/auth")
	{
		auth.POST("/register", handlers.Register)
		auth.POST("/login", handlers.Login)
	}

	protected := router.Group("/api")
	protected.Use(handlers.AuthMiddleware())
	{
		// Food Logs
		protected.POST("/food/logs", handlers.CreateFoodLog)
		protected.GET("/food/logs", handlers.GetFoodLogs)
		protected.PUT("/food/logs/:id", handlers.UpdateFoodLog)
		protected.DELETE("/food/logs/:id", handlers.DeleteFoodLog)

		// Morning Routines
		protected.POST("/morning-routines", handlers.CreateMorningRoutine)
		protected.GET("/morning-routines", handlers.GetMorningRoutines)
		protected.PUT("/morning-routines/:id", handlers.UpdateMorningRoutine)
		protected.DELETE("/morning-routines/:id", handlers.DeleteMorningRoutine)

		// Activity Targets
		protected.POST("/targets", handlers.CreateActivityTarget)
		protected.GET("/targets", handlers.GetActivityTargets)
		protected.PUT("/targets/:id", handlers.UpdateActivityTarget)
		protected.PATCH("/targets/:id/progress", handlers.UpdateActivityProgress)
		protected.DELETE("/targets/:id", handlers.DeleteActivityTarget)

		// Courses
		protected.POST("/courses", handlers.CreateCourse)
		protected.GET("/courses", handlers.GetCourses)
		protected.PUT("/courses/:id", handlers.UpdateCourse)
		protected.PATCH("/courses/:id/progress", handlers.UpdateCourseProgress)
		protected.DELETE("/courses/:id", handlers.DeleteCourse)

		// Job Applications
		protected.POST("/jobs", handlers.CreateJobApplication)
		protected.GET("/jobs", handlers.GetJobApplications)
		protected.PUT("/jobs/:id", handlers.UpdateJobApplication)
		protected.DELETE("/jobs/:id", handlers.DeleteJobApplication)

		// Analytics Endpoints
		protected.GET("/analytics/dashboard", handlers.GetDashboard)
		protected.GET("/analytics/dashboard/:date", handlers.GetDashboardByDate)
		protected.GET("/analytics/weekly", handlers.GetWeeklyAnalytics)
		protected.GET("/analytics/monthly", handlers.GetMonthlyAnalytics)
		protected.GET("/analytics/streaks", handlers.GetStreaks)
		protected.GET("/analytics/calories-trend", handlers.GetCaloriesTrend)
		protected.GET("/analytics/macros", handlers.GetMacroBreakdown)
		protected.GET("/analytics/goals-progress", handlers.GetGoalsProgress)
		protected.POST("/analytics/report", handlers.GenerateReport)
		protected.GET("/analytics/export", handlers.ExportAnalytics)
		protected.GET("/analytics/overview", handlers.GetAnalyticsOverview)

		// Notifications Endpoints
		protected.GET("/notifications", handlers.GetNotifications)
		protected.GET("/notifications/unread", handlers.GetUnreadNotifications)
		protected.PUT("/notifications/:id/read", handlers.MarkAsRead)
		protected.PUT("/notifications/read-all", handlers.MarkAllAsRead)
		protected.DELETE("/notifications/:id", handlers.DeleteNotification)
		protected.POST("/notifications/reminder", handlers.SendReminder)
		protected.POST("/notifications/alert", handlers.SendAlert)
		protected.POST("/notifications/schedule-daily", handlers.ScheduleDailyReminders)
		protected.GET("/notifications/stats", handlers.GetNotificationStats)
		protected.POST("/notifications/check-missing", handlers.CheckMissingLogs)
		protected.GET("/notifications/preferences", handlers.GetNotificationPreferences)
		protected.PUT("/notifications/preferences", handlers.UpdateNotificationPreferences)

		// Sync Endpoints
		protected.POST("/sync/push", sync.PushSync)
		protected.GET("/sync/pull", sync.PullSync)
		protected.POST("/sync/merge", sync.MergeSync)
		protected.GET("/sync/status", sync.SyncStatus)
		protected.POST("/sync/full", sync.FullSync)

		// WebSocket
		protected.GET("/ws", handlers.ServeWS)

		// Dashboard
		protected.GET("/dashboard/summary", handlers.GetDashboardSummary)

		// Habits
		protected.POST("/habits", handlers.CreateHabit)
		protected.GET("/habits", handlers.GetHabits)
		protected.PUT("/habits/:id", handlers.UpdateHabit)
		protected.DELETE("/habits/:id", handlers.DeleteHabit)
		protected.POST("/habits/:id/log", handlers.LogHabit)
		protected.GET("/habits/:id/streak", handlers.GetHabitStreak)

		// Water
		protected.POST("/water/log", handlers.LogWater)
		protected.GET("/water/logs", handlers.GetWaterLogs)
		protected.PUT("/water/goal", handlers.UpdateWaterGoal)
		protected.GET("/water/goal", handlers.GetWaterGoal)

		// Sleep
		protected.POST("/sleep/log", handlers.LogSleep)
		protected.GET("/sleep/logs", handlers.GetSleepLogs)
	}

	log.Printf("🚀 Server starting on port %s", cfg.ServerPort)
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

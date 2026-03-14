package handlers

import (
	"fmt"
	"vitality-pulse/internal/db"
	"vitality-pulse/internal/models"
	"vitality-pulse/internal/services"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

var analyticsService = services.NewAnalyticsService()
var pdfService = services.NewPDFService()

// GetDashboard returns dashboard data for today
// GET /api/analytics/dashboard
func GetDashboard(c *gin.Context) {
	userID := c.GetInt64("user_id")

	stats, err := analyticsService.GetDailyStats(userID, time.Now())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch dashboard data"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetDashboardByDate returns dashboard data for a specific date
// GET /api/analytics/dashboard/:date (format: YYYY-MM-DD)
func GetDashboardByDate(c *gin.Context) {
	userID := c.GetInt64("user_id")
	dateStr := c.Param("date")

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format. Use YYYY-MM-DD"})
		return
	}

	stats, err := analyticsService.GetDailyStats(userID, date)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch dashboard data"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetWeeklyAnalytics returns analytics for a specific week
// GET /api/analytics/weekly?week_start=YYYY-MM-DD
func GetWeeklyAnalytics(c *gin.Context) {
	userID := c.GetInt64("user_id")
	weekStartStr := c.DefaultQuery("week_start", time.Now().Format("2006-01-02"))

	weekStart, err := time.Parse("2006-01-02", weekStartStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format. Use YYYY-MM-DD"})
		return
	}

	report, err := analyticsService.GetWeeklyStats(userID, weekStart)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch weekly analytics"})
		return
	}

	c.JSON(http.StatusOK, report)
}

// GetMonthlyAnalytics returns analytics for a specific month
// GET /api/analytics/monthly?year=2024&month=3
func GetMonthlyAnalytics(c *gin.Context) {
	userID := c.GetInt64("user_id")
	yearStr := c.Query("year")
	monthStr := c.Query("month")

	if yearStr == "" || monthStr == "" {
		now := time.Now()
		yearStr = strconv.Itoa(now.Year())
		monthStr = strconv.Itoa(int(now.Month()))
	}

	year, err := strconv.Atoi(yearStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid year"})
		return
	}

	month, err := strconv.Atoi(monthStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid month"})
		return
	}

	data, err := analyticsService.GetMonthlyAnalytics(userID, year, time.Month(month))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch monthly analytics"})
		return
	}

	c.JSON(http.StatusOK, data)
}

// GetStreaks returns all habit streaks for a user
// GET /api/analytics/streaks
func GetStreaks(c *gin.Context) {
	userID := c.GetInt64("user_id")

	if err := analyticsService.CalculateStreaks(userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to calculate streaks"})
		return
	}

	// Fetch updated streaks
	var streaks []models.HabitStreak
	// Use database to fetch - for now return empty
	c.JSON(http.StatusOK, gin.H{"streaks": streaks})
}

// GetCaloriesTrend returns calorie trend for the last N days
// GET /api/analytics/calories-trend?days=30
func GetCaloriesTrend(c *gin.Context) {
	userID := c.GetInt64("user_id")
	daysStr := c.DefaultQuery("days", "30")

	days, err := strconv.Atoi(daysStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid days parameter"})
		return
	}

	type TrendResult struct {
		Date     time.Time `json:"date"`
		Calories int       `json:"calories"`
	}
	var results []TrendResult

	db.GetDB().Model(&models.FoodLog{}).
		Select("DATE(date) as date, SUM(calories) as calories").
		Where("user_id = ? AND date > ?", userID, time.Now().AddDate(0, 0, -days)).
		Group("DATE(date)").
		Order("date ASC").
		Scan(&results)

	c.JSON(http.StatusOK, gin.H{
		"user_id": userID,
		"period":  days,
		"trends":  results,
	})
}

// GetMacroBreakdown returns macro breakdown for a date range
// GET /api/analytics/macros?start_date=YYYY-MM-DD&end_date=YYYY-MM-DD
func GetMacroBreakdown(c *gin.Context) {
	userID := c.GetInt64("user_id")
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	if startDateStr == "" || endDateStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "start_date and end_date are required"})
		return
	}

	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid start_date format"})
		return
	}

	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid end_date format"})
		return
	}

	var result struct {
		Protein float64 `json:"protein"`
		Carbs   float64 `json:"carbs"`
		Fat     float64 `json:"fat"`
	}

	db.GetDB().Model(&models.FoodLog{}).
		Select("SUM(protein) as protein, SUM(carbs) as carbs, SUM(fat) as fat").
		Where("user_id = ? AND date BETWEEN ? AND ?", userID, startDate, endDate).
		Scan(&result)

	c.JSON(http.StatusOK, gin.H{
		"user_id":    userID,
		"start_date": startDate,
		"end_date":   endDate,
		"macros":     result,
	})
}

// GetGoalsProgress returns goals completion progress
// GET /api/analytics/goals-progress
func GetGoalsProgress(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var goals []models.ActivityTarget
	// Query database for user's goals

	c.JSON(http.StatusOK, gin.H{
		"user_id": userID,
		"goals":   goals,
	})
}

// GenerateReport generates and returns a comprehensive report
// POST /api/analytics/report?type=weekly (type: daily, weekly, monthly)
func GenerateReport(c *gin.Context) {
	userID := c.GetInt64("user_id")
	reportType := c.DefaultQuery("type", "weekly")

	// Get latest weekly report for PDF
	if reportType == "pdf" {
		GetPDFReport(c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id":      userID,
		"report_type":  reportType,
		"generated_at": time.Now(),
	})
}

// GetPDFReport generates and serves a PDF report
// GET /api/analytics/report/pdf
func GetPDFReport(c *gin.Context) {
	userID := c.GetInt64("user_id")

	// 1. Get User
	var user models.User
	if err := db.GetDB().First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// 2. Get latest weekly report
	var report models.WeeklyReport
	if err := db.GetDB().Where("user_id = ?", userID).Order("week_start DESC").First(&report).Error; err != nil {
		// If no report exists, generate one on the fly
		err = analyticsService.GenerateWeeklyReport(userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate report data"})
			return
		}
		db.GetDB().Where("user_id = ?", userID).Order("week_start DESC").First(&report)
	}

	// 3. Generate PDF
	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=weekly_report_%s.pdf", report.WeekStart.Format("2006-01-02")))

	if err := pdfService.GenerateWeeklyPDF(&report, &user, c.Writer); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate PDF"})
		return
	}
}

// ExportAnalytics exports analytics data as CSV/JSON
// GET /api/analytics/export?format=csv&period=monthly
func ExportAnalytics(c *gin.Context) {
	userID := c.GetInt64("user_id")
	format := c.DefaultQuery("format", "json")
	period := c.DefaultQuery("period", "monthly")

	if format == "csv" {
		c.Header("Content-Type", "text/csv")
		c.Header("Content-Disposition", "attachment; filename=analytics.csv")
		// Generate CSV data
		c.String(http.StatusOK, "date,calories,protein,carbs,fat\n")
	} else {
		c.JSON(http.StatusOK, gin.H{
			"user_id": userID,
			"period":  period,
			"data":    []interface{}{},
		})
	}
}

// GetAnalyticsOverview returns overview of all metrics
// GET /api/analytics/overview
func GetAnalyticsOverview(c *gin.Context) {
	userID := c.GetInt64("user_id")

	today := time.Now()
	weekStart := today.AddDate(0, 0, -int(today.Weekday()))

	dailyStats, _ := analyticsService.GetDailyStats(userID, today)
	weeklyStats, _ := analyticsService.GetWeeklyStats(userID, weekStart)

	overview := map[string]interface{}{
		"user_id":      userID,
		"today":        dailyStats,
		"this_week":    weeklyStats,
		"last_updated": time.Now(),
	}

	c.JSON(http.StatusOK, overview)
}

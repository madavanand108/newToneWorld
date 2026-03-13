package models

import (
	"time"
)

// ============= USER MODEL =============
type User struct {
	ID         int64      `gorm:"primaryKey" json:"id"`
	Email      string     `gorm:"uniqueIndex" json:"email"`
	Password   string     `json:"-"`
	Name       string     `json:"name"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	LastSyncAt *time.Time `json:"last_sync_at"`
}

// ============= MORNING ROUTINE MODEL =============
type MorningRoutine struct {
	ID        int64      `gorm:"primaryKey" json:"id"`
	UserID    int64      `json:"user_id"`
	Date      time.Time  `json:"date"`
	Tasks     []byte     `gorm:"type:jsonb" json:"tasks"`
	Notes     string     `json:"notes"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	SyncedAt  *time.Time `json:"synced_at"`
}

// ============= FOOD LOG MODEL =============
type FoodLog struct {
	ID        int64      `gorm:"primaryKey" json:"id"`
	UserID    int64      `json:"user_id"`
	Date      time.Time  `json:"date"`
	Meal      string     `json:"meal"`
	FoodItem  string     `json:"food_item"`
	Calories  int        `json:"calories"`
	Protein   float64    `json:"protein"`
	Carbs     float64    `json:"carbs"`
	Fat       float64    `json:"fat"`
	Notes     string     `json:"notes"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	SyncedAt  *time.Time `json:"synced_at"`
}

// ============= ACTIVITY TARGET MODEL =============
type ActivityTarget struct {
	ID        int64      `gorm:"primaryKey" json:"id"`
	UserID    int64      `json:"user_id"`
	Title     string     `json:"title"`
	Category  string     `json:"category"`
	Goal      int        `json:"goal"`
	Current   int        `json:"current"`
	Unit      string     `json:"unit"`
	Frequency string     `json:"frequency"`
	Status    string     `json:"status"`
	StartDate *time.Time `json:"start_date"`
	EndDate   *time.Time `json:"end_date"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	SyncedAt  *time.Time `json:"synced_at"`
}

// ============= COURSE MODEL =============
type Course struct {
	ID               int64      `gorm:"primaryKey" json:"id"`
	UserID           int64      `json:"user_id"`
	Title            string     `json:"title"`
	Platform         string     `json:"platform"`
	Category         string     `json:"category"`
	Status           string     `json:"status"`
	Progress         int        `json:"progress"`
	TotalLessons     int        `json:"total_lessons"`
	CompletedLessons int        `json:"completed_lessons"`
	Notes            string     `json:"notes"`
	EnrolledAt       time.Time  `json:"enrolled_at"`
	CompletedAt      *time.Time `json:"completed_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	SyncedAt         *time.Time `json:"synced_at"`
}

// ============= JOB APPLICATION MODEL =============
type JobApplication struct {
	ID          int64      `gorm:"primaryKey" json:"id"`
	UserID      int64      `json:"user_id"`
	CompanyName string     `json:"company_name"`
	JobTitle    string     `json:"job_title"`
	JobURL      string     `json:"job_url"`
	Status      string     `json:"status"`
	Notes       string     `json:"notes"`
	AppliedAt   time.Time  `json:"applied_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	SyncedAt    *time.Time `json:"synced_at"`
}

// ============= SYNC QUEUE MODEL =============
type SyncQueue struct {
	ID        int64      `gorm:"primaryKey" json:"id"`
	UserID    int64      `gorm:"index:idx_user_sync" json:"user_id"`
	TableName string     `json:"table_name"`
	Action    string     `json:"action"`
	RecordID  int64      `json:"record_id"`
	Data      []byte     `gorm:"type:jsonb" json:"data"`
	CreatedAt time.Time  `json:"created_at"`
	SyncedAt  *time.Time `gorm:"index:idx_synced" json:"synced_at"`
}

// ============= HABIT MODEL =============
type Habit struct {
	ID          int64     `gorm:"primaryKey" json:"id"`
	UserID      int64     `json:"user_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Category    string    `json:"category"`
	Frequency   string    `json:"frequency"`
	TargetDays  int       `json:"target_days"`
	Color       string    `json:"color"`
	Icon        string    `json:"icon"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ============= HABIT LOG MODEL =============
type HabitLog struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	HabitID   int64     `json:"habit_id"`
	UserID    int64     `json:"user_id"`
	Date      time.Time `json:"date"`
	Completed bool      `json:"completed"`
	Notes     string    `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
}

// ============= WATER LOG MODEL =============
type WaterLog struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	UserID    int64     `json:"user_id"`
	Date      time.Time `json:"date"`
	AmountML  int       `json:"amount_ml"`
	LoggedAt  time.Time `json:"logged_at"`
	CreatedAt time.Time `json:"created_at"`
}

// ============= WATER GOAL MODEL =============
type WaterGoal struct {
	ID          int64     `gorm:"primaryKey" json:"id"`
	UserID      int64     `gorm:"uniqueIndex" json:"user_id"`
	DailyGoalML int       `json:"daily_goal_ml"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ============= SLEEP LOG MODEL =============
type SleepLog struct {
	ID              int64     `gorm:"primaryKey" json:"id"`
	UserID          int64     `json:"user_id"`
	Date            time.Time `json:"date"`
	SleepTime       time.Time `json:"sleep_time"`
	WakeTime        time.Time `json:"wake_time"`
	DurationMinutes int       `json:"duration_minutes"`
	Quality         int       `json:"quality"`
	Notes           string    `json:"notes"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// ============= NOTIFICATION MODEL =============
type Notification struct {
	ID           int64      `gorm:"primaryKey" json:"id"`
	UserID       int64      `gorm:"index:idx_user_notifications" json:"user_id"`
	Title        string     `json:"title"`
	Message      string     `json:"message"`
	Type         string     `json:"type"`     // reminder, alert, achievement, goal, message
	Priority     string     `json:"priority"` // low, normal, high, urgent
	RelatedTable string     `json:"related_table"`
	RelatedID    *int64     `json:"related_id"`
	IsRead       bool       `json:"is_read"`
	ReadAt       *time.Time `json:"read_at"`
	ScheduledAt  *time.Time `json:"scheduled_at"`
	CreatedAt    time.Time  `json:"created_at"`
}

// ============= HABIT STREAK MODEL =============
type HabitStreak struct {
	ID            int64      `gorm:"primaryKey" json:"id"`
	UserID        int64      `gorm:"index:idx_user_streaks" json:"user_id"`
	HabitName     string     `json:"habit_name"`
	RelatedTable  string     `json:"related_table"`
	CurrentStreak int        `json:"current_streak"`
	BestStreak    int        `json:"best_streak"`
	LastCompleted *time.Time `json:"last_completed_at"`
	StreakStarted *time.Time `json:"streak_started_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// ============= WEEKLY REPORT MODEL =============
type WeeklyReport struct {
	ID                           int64     `gorm:"primaryKey" json:"id"`
	UserID                       int64     `gorm:"index:idx_user_weekly_reports" json:"user_id"`
	WeekStart                    time.Time `json:"week_start"`
	WeekEnd                      time.Time `json:"week_end"`
	TotalCalories                int       `json:"total_calories"`
	AvgCaloriesPerDay            float64   `json:"avg_calories_per_day"`
	CaloriesGoalMet              bool      `json:"calories_goal_met"`
	MorningRoutineCompletionRate float64   `json:"morning_routine_completion_rate"`
	CompletedGoals               int       `json:"completed_goals"`
	TotalGoals                   int       `json:"total_goals"`
	FoodLogsCount                int       `json:"food_logs_count"`
	CoursesHoursSpent            float64   `json:"courses_hours_spent"`
	Summary                      string    `json:"summary"`
	CreatedAt                    time.Time `json:"created_at"`
}

// ============= ANALYTICS CACHE MODEL =============
type AnalyticsCache struct {
	ID          int64      `gorm:"primaryKey" json:"id"`
	UserID      int64      `gorm:"index:idx_user_analytics" json:"user_id"`
	MetricName  string     `json:"metric_name"`
	MetricValue []byte     `gorm:"type:jsonb" json:"metric_value"`
	PeriodType  string     `json:"period_type"` // daily, weekly, monthly, yearly
	PeriodDate  *time.Time `json:"period_date"`
	CachedAt    time.Time  `json:"cached_at"`
	ExpiresAt   *time.Time `json:"expires_at"`
}

// ============= UPDATE USER MODEL WITH NEW FIELDS =============
type UserProfile struct {
	ID               int64     `gorm:"primaryKey" json:"id"`
	UserID           int64     `gorm:"uniqueIndex" json:"user_id"`
	DailyCalorieGoal int       `json:"daily_calorie_goal"`
	PreferredUnit    string    `json:"preferred_unit"` // kg, lbs
	Theme            string    `json:"theme"`          // light, dark
	NotificationsOn  bool      `json:"notifications_on"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// ============= DTO MODELS FOR API RESPONSES =============

// DashboardStats - Daily statistics for dashboard
type DashboardStats struct {
	Date                         string       `json:"date"`
	TotalCalories                int          `json:"total_calories"`
	CaloriesGoal                 int          `json:"calories_goal"`
	CaloriesRemaining            int          `json:"calories_remaining"`
	MacroBreakdown               MacroStats   `json:"macro_breakdown"`
	MorningRoutineCompleted      bool         `json:"morning_routine_completed"`
	MorningRoutineCompletionRate float64      `json:"morning_routine_completion_rate"`
	ActiveGoals                  int          `json:"active_goals"`
	CompletedGoals               int          `json:"completed_goals"`
	StreakData                   []StreakInfo `json:"streak_data"`
}

type MacroStats struct {
	Protein float64 `json:"protein"`
	Carbs   float64 `json:"carbs"`
	Fat     float64 `json:"fat"`
}

type StreakInfo struct {
	HabitName     string `json:"habit_name"`
	CurrentStreak int    `json:"current_streak"`
	BestStreak    int    `json:"best_streak"`
}

// WeeklyAnalytics - Week comparison data
type WeeklyAnalytics struct {
	CurrentWeek  WeeklyReport   `json:"current_week"`
	PreviousWeek WeeklyReport   `json:"previous_week"`
	Improvement  WeekComparison `json:"improvement"`
}

type WeekComparison struct {
	CaloriesChange       float64 `json:"calories_change"`
	CompletionRateChange float64 `json:"completion_rate_change"`
	GoalProgressChange   float64 `json:"goal_progress_change"`
	StreakImprovement    int     `json:"streak_improvement"`
}

// AnalyticsReport - Full analytics for a user
type AnalyticsReport struct {
	UserId              int64            `json:"user_id"`
	Period              string           `json:"period"` // daily, weekly, monthly
	DailyStats          []DashboardStats `json:"daily_stats"`
	WeeklyComparison    WeeklyAnalytics  `json:"weekly_comparison"`
	TopAchievements     []string         `json:"top_achievements"`
	AreasForImprovement []string         `json:"areas_for_improvement"`
	RecommendedActions  []string         `json:"recommended_actions"`
}

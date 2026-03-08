-- ====================================================================
-- DATABASE SCHEMA FOR ACTIVITY TRACKER
-- This SQL creates all tables needed for the application
-- ====================================================================

-- Drop existing tables (only for development)
-- In production, use migrations instead

-- ====================================================================
-- 1. USERS TABLE
-- ====================================================================
-- Stores user account information
-- Why this structure:
--   - email: Unique identifier for login
--   - password: Hashed with bcrypt (never store plain text!)
--   - last_sync_at: Tracks when user last synced with cloud

CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,                    -- Hash of password using bcrypt
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_sync_at TIMESTAMP NULL
);

CREATE INDEX idx_users_email ON users(email);         -- Speed up login queries

-- ====================================================================
-- 2. MORNING ROUTINES TABLE
-- ====================================================================
-- Stores daily morning routine completion
-- Why JSONB for tasks:
--   - Flexible structure: Each user can have different tasks
--   - Example: [{"name":"Meditation","completed":true}...]
--   - Easier to modify without schema changes

CREATE TABLE morning_routines (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    date DATE NOT NULL,                               -- What day (YYYY-MM-DD)
    tasks JSONB NOT NULL DEFAULT '[]',                -- Array of tasks in JSON format
    notes TEXT,                                       -- Additional notes/comments
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    synced_at TIMESTAMP NULL                          -- NULL = not yet synced to cloud
);

CREATE UNIQUE INDEX idx_morning_routines_user_date ON morning_routines(user_id, date);
CREATE INDEX idx_morning_routines_synced ON morning_routines(synced_at);

-- ====================================================================
-- 3. FOOD LOGS TABLE
-- ====================================================================
-- Stores food consumption with nutritional data
-- Why separate columns for nutrients:
--   - Enables filtering by caloric intake, protein, etc.
--   - Supports analytics and reports

CREATE TABLE food_logs (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    date DATE NOT NULL,                               -- Which day consumed
    meal VARCHAR(50) NOT NULL,                        -- "breakfast", "lunch", "dinner", "snack"
    food_item VARCHAR(255) NOT NULL,                  -- What was eaten
    calories INTEGER NOT NULL,                        -- Total calories
    protein DECIMAL(5,2) DEFAULT 0,                   -- In grams
    carbs DECIMAL(5,2) DEFAULT 0,                     -- In grams
    fat DECIMAL(5,2) DEFAULT 0,                       -- In grams
    notes TEXT,                                       -- Any additional info
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    synced_at TIMESTAMP NULL
);

CREATE INDEX idx_food_logs_user_date ON food_logs(user_id, date);
CREATE INDEX idx_food_logs_meal ON food_logs(user_id, meal, date);
CREATE INDEX idx_food_logs_synced ON food_logs(synced_at);

-- ====================================================================
-- 4. ACTIVITY TARGETS TABLE
-- ====================================================================
-- Stores daily/weekly goals and progress
-- Why separate goal vs current:
--   - Track progress dynamically
--   - Support multiple goal frequencies
--   - Enable weekly vs daily comparisons

CREATE TABLE activity_targets (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,                      -- Goal description
    category VARCHAR(50) NOT NULL,                    -- "fitness", "health", "learning", "work"
    goal INTEGER NOT NULL,                            -- Target value to reach
    current INTEGER DEFAULT 0,                        -- Current progress
    unit VARCHAR(50) NOT NULL,                        -- "steps", "pages", "hours", "entries"
    frequency VARCHAR(50) NOT NULL,                   -- "daily", "weekly", "monthly"
    status VARCHAR(50) DEFAULT 'active',              -- "active", "completed", "abandoned"
    start_date DATE NOT NULL,
    end_date DATE NULL,                               -- NULL = ongoing goal
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    synced_at TIMESTAMP NULL
);

CREATE INDEX idx_activity_targets_user_status ON activity_targets(user_id, status);
CREATE INDEX idx_activity_targets_synced ON activity_targets(synced_at);

-- ====================================================================
-- 5. COURSES TABLE
-- ====================================================================
-- Tracks course enrollments and progress
-- Why separate total vs completed lessons:
--   - Easy progress percentage calculation
--   - Support for different course types
--   - Track learning velocity

CREATE TABLE courses (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,                      -- Course name
    platform VARCHAR(100) NOT NULL,                   -- "Udemy", "Coursera", "YouTube", "Local"
    category VARCHAR(100) NOT NULL,                   -- "programming", "design", "business", etc.
    status VARCHAR(50) DEFAULT 'enrolled',            -- "enrolled", "completed", "dropped"
    progress INTEGER DEFAULT 0,                       -- Percentage (0-100)
    total_lessons INTEGER NOT NULL,                   -- Total sections/lessons
    completed_lessons INTEGER DEFAULT 0,              -- How many completed
    notes TEXT,                                       -- Summary/review/takeaways
    enrolled_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP NULL,                      -- When finished
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    synced_at TIMESTAMP NULL
);

CREATE INDEX idx_courses_user_status ON courses(user_id, status);
CREATE INDEX idx_courses_synced ON courses(synced_at);

-- ====================================================================
-- 6. JOB APPLICATIONS TABLE
-- ====================================================================
-- Tracks job applications and follow-ups (Cloud Only Feature)
-- Why separate fields:
--   - Easy to search by company, status
--   - Support for analytics/tracking
--   - Multiple apply states

CREATE TABLE job_applications (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    company_name VARCHAR(255) NOT NULL,               -- Company name
    job_title VARCHAR(255) NOT NULL,                  -- Position
    job_url TEXT,                                     -- Link to job posting
    status VARCHAR(50) DEFAULT 'applied',             -- "applied", "rejected", "interview", "offered"
    notes TEXT,                                       -- Feedback, salary, interview notes
    applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    synced_at TIMESTAMP NULL
);

CREATE INDEX idx_job_apps_user_status ON job_applications(user_id, status);
CREATE INDEX idx_job_apps_company ON job_applications(user_id, company_name);
CREATE INDEX idx_job_apps_synced ON job_applications(synced_at);

-- ====================================================================
-- 7. SYNC QUEUE TABLE
-- ====================================================================
-- Stores pending offline changes waiting to sync with cloud
-- This is the HEART of offline-first architecture
-- 
-- How it works:
-- 1. User creates food_log while offline
-- 2. App inserts into food_logs table (local)
-- 3. App also inserts into sync_queue with the data
-- 4. When online, sync service reads sync_queue
-- 5. Pushes changes to server
-- 6. Server updates remote database
-- 7. Local app marks as synced_at = NOW()
-- 8. Eventually sync_queue entry can be deleted

CREATE TABLE sync_queue (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    table_name VARCHAR(100) NOT NULL,                 -- "food_logs", "morning_routines", etc.
    action VARCHAR(50) NOT NULL,                      -- "create", "update", "delete"
    record_id INTEGER NOT NULL,                       -- Which record id changed
    data JSONB NOT NULL,                              -- The actual data to sync
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    synced_at TIMESTAMP NULL                          -- NULL = pending, timestamp = already synced
);

CREATE INDEX idx_sync_queue_user_synced ON sync_queue(user_id, synced_at);
CREATE INDEX idx_sync_queue_pending ON sync_queue(synced_at) WHERE synced_at IS NULL;

-- ====================================================================
-- UNDERSTANDING THE JSONB COLUMN TYPE
-- ====================================================================
/*
PostgreSQL's JSONB (Binary JSON) is like storing JavaScript objects in a database.

Example for morning_routines.tasks:
{
    "tasks": [
        {
            "name": "Meditation",
            "completed": true,
            "duration_minutes": 10
        },
        {
            "name": "Exercise",
            "completed": false,
            "duration_minutes": 30
        }
    ]
}

Query Examples:
- Find who completed meditation today:
  SELECT * FROM morning_routines 
  WHERE date = '2024-03-08' 
  AND tasks @> '[{"name": "Meditation", "completed": true}]';

- Get all tasks for a user on a date:
  SELECT tasks FROM morning_routines 
  WHERE user_id = 1 AND date = '2024-03-08';
*/

-- ====================================================================
-- UNDERSTANDING NULL vs NOT NULL
-- ====================================================================
/*
synced_at TIMESTAMP NULL:
- If value is NULL = not yet synced to cloud
- If value has timestamp = already synced

This is used for tracking which records need to be pushed to server.

Example:
- Food log created at 2:30 PM offline → synced_at = NULL
- User goes online → sync service runs
- Data sent to server → synced_at = 3:45 PM (current time)
*/

-- ====================================================================
-- UNDERSTANDING FOREIGN KEYS
-- ====================================================================
/*
REFERENCES users(id) ON DELETE CASCADE:
- When a user is deleted, all their data is automatically deleted
- Prevents orphaned records
- Maintains data integrity

Example:
- User ID 42 wants to delete their account
- DELETE FROM users WHERE id = 42;
- Automatically cascades:
  - All morning_routines for user 42 deleted
  - All food_logs for user 42 deleted
  - All courses for user 42 deleted
  - etc.
*/

-- ====================================================================
-- SAMPLE QUERIES
-- ====================================================================

-- Get all pending changes (not yet synced) for a user:
-- SELECT * FROM sync_queue WHERE user_id = 1 AND synced_at IS NULL;

-- Get today's food intake for a user:
-- SELECT * FROM food_logs WHERE user_id = 1 AND date = CURRENT_DATE;

-- Get calories consumed today:
-- SELECT SUM(calories) FROM food_logs WHERE user_id = 1 AND date = CURRENT_DATE;

-- Get user's active goals:
-- SELECT * FROM activity_targets WHERE user_id = 1 AND status = 'active';

-- Get course progress:
-- SELECT title, completed_lessons, total_lessons, 
--        ROUND(100 * completed_lessons::numeric / total_lessons, 2) as progress_percent
-- FROM courses WHERE user_id = 1 AND status = 'enrolled';

-- Get job application status breakdown:
-- SELECT status, COUNT(*) FROM job_applications WHERE user_id = 1 GROUP BY status;

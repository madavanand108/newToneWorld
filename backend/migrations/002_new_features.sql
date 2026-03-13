-- ====================================================================
-- MIGRATION 002: NEW FEATURES - Habits, Water, Sleep
-- ====================================================================

-- ====================================================================
-- 1. HABITS TABLE
-- ====================================================================
CREATE TABLE IF NOT EXISTS habits (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    category VARCHAR(100) DEFAULT 'general',   -- "health","fitness","learning","productivity"
    frequency VARCHAR(50) DEFAULT 'daily',      -- "daily","weekdays","weekly"
    target_days INTEGER DEFAULT 7,              -- target consecutive days
    color VARCHAR(20) DEFAULT '#6366f1',        -- UI color
    icon VARCHAR(50) DEFAULT '🎯',
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_habits_user_active ON habits(user_id, is_active);

-- ====================================================================
-- 2. HABIT LOGS TABLE (daily check-ins)
-- ====================================================================
CREATE TABLE IF NOT EXISTS habit_logs (
    id SERIAL PRIMARY KEY,
    habit_id INTEGER NOT NULL REFERENCES habits(id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    date DATE NOT NULL,
    completed BOOLEAN DEFAULT true,
    notes TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX idx_habit_logs_unique ON habit_logs(habit_id, date);
CREATE INDEX idx_habit_logs_user_date ON habit_logs(user_id, date);

-- ====================================================================
-- 3. WATER LOGS TABLE
-- ====================================================================
CREATE TABLE IF NOT EXISTS water_logs (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    date DATE NOT NULL,
    amount_ml INTEGER NOT NULL DEFAULT 0,
    logged_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_water_logs_user_date ON water_logs(user_id, date);

-- ====================================================================
-- 4. WATER GOALS TABLE (daily target per user)
-- ====================================================================
CREATE TABLE IF NOT EXISTS water_goals (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE UNIQUE,
    daily_goal_ml INTEGER NOT NULL DEFAULT 2500,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- ====================================================================
-- 5. SLEEP LOGS TABLE
-- ====================================================================
CREATE TABLE IF NOT EXISTS sleep_logs (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    date DATE NOT NULL,                           -- the date you went to sleep
    sleep_time TIMESTAMP NOT NULL,               -- when you fell asleep
    wake_time TIMESTAMP NOT NULL,                -- when you woke up
    duration_minutes INTEGER,                    -- auto-calculated
    quality INTEGER DEFAULT 3,                   -- 1 (poor) to 5 (excellent)
    notes TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX idx_sleep_logs_user_date ON sleep_logs(user_id, date);
CREATE INDEX idx_sleep_logs_user ON sleep_logs(user_id);

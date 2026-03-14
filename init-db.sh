#!/bin/bash
# ProgressPulse - Database Initialization Script
# This script initializes the PostgreSQL database for development/testing

set -e

echo "🗄️ ProgressPulse Database Initialization"
echo "==========================================="

# Check if PostgreSQL is installed
if ! command -v psql &> /dev/null; then
    echo "❌ PostgreSQL is not installed or psql is not in PATH"
    echo "Please install PostgreSQL first"
    exit 1
fi

# Configuration
DB_HOST=${DB_HOST:-localhost}
DB_PORT=${DB_PORT:-5432}
DB_USER=${DB_USER:-postgres}
DB_PASSWORD=${DB_PASSWORD:-postgres}
DB_NAME=${DB_NAME:-progress_pulse_dev}

echo "📝 Database Configuration:"
echo "  Host: $DB_HOST"
echo "  Port: $DB_PORT"
echo "  User: $DB_USER"
echo "  Database: $DB_NAME"
echo ""

# Check if PostgreSQL is running
echo "🔍 Checking PostgreSQL connection..."
if ! PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -U $DB_USER -d postgres -c "SELECT 1;" > /dev/null 2>&1; then
    echo "❌ Cannot connect to PostgreSQL"
    echo "Make sure PostgreSQL is running on $DB_HOST:$DB_PORT"
    exit 1
fi
echo "✅ PostgreSQL connection successful"
echo ""

# Drop existing database if it exists
echo "🗑️ Dropping existing database (if exists)..."
PGPASSWORD=$DB_PASSWORD dropdb -h $DB_HOST -U $DB_USER -p $DB_PORT --if-exists $DB_NAME 2>/dev/null || true
echo "✅ Database dropped"
echo ""

# Create fresh database
echo "📦 Creating new database..."
PGPASSWORD=$DB_PASSWORD createdb -h $DB_HOST -U $DB_USER -p $DB_PORT $DB_NAME
echo "✅ Database created: $DB_NAME"
echo ""

# Run migrations
echo "🔄 Running migrations..."
echo "  - Running: 001_initial_schema.sql"
PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -U $DB_USER -d $DB_NAME -f migrations/001_initial_schema.sql

if [ -f migrations/002_new_features.sql ]; then
    echo "  - Running: 002_new_features.sql"
    PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -U $DB_USER -d $DB_NAME -f migrations/002_new_features.sql
fi

echo "✅ Migrations completed"
echo ""

# Verify tables
echo "📊 Verifying database tables..."
PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -U $DB_USER -d $DB_NAME -c "\dt"
echo ""

echo "✅ Database initialization complete!"
echo ""
echo "📍 Database Info:"
echo "  Host: $DB_HOST:$DB_PORT"
echo "  Database: $DB_NAME"
echo "  User: $DB_USER"
echo ""
echo "🚀 Ready to start the application!"

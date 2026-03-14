@echo off
REM ProgressPulse - Database Initialization Script (Windows)
REM This script initializes the PostgreSQL database for development/testing

setlocal enabledelayedexpansion

echo ProgressPulse Database Initialization
echo ======================================

REM Configuration
set DB_HOST=%DB_HOST:~0%
if "!DB_HOST!"=="" set DB_HOST=localhost

set DB_PORT=%DB_PORT:~0%
if "!DB_PORT!"=="" set DB_PORT=5432

set DB_USER=%DB_USER:~0%
if "!DB_USER!"=="" set DB_USER=postgres

set DB_PASSWORD=%DB_PASSWORD:~0%
if "!DB_PASSWORD!"=="" set DB_PASSWORD=postgres

set DB_NAME=%DB_NAME:~0%
if "!DB_NAME!"=="" set DB_NAME=progress_pulse_dev

echo Database Configuration:
echo   Host: !DB_HOST!
echo   Port: !DB_PORT!
echo   User: !DB_USER!
echo   Database: !DB_NAME!
echo.

REM Check if psql is available
where psql >nul 2>nul
if %ERRORLEVEL% neq 0 (
    echo PostgreSQL is not installed or psql is not in PATH
    echo Please install PostgreSQL first
    exit /b 1
)

echo Checking PostgreSQL connection...
setlocal
set PGPASSWORD=!DB_PASSWORD!
psql -h !DB_HOST! -U !DB_USER! -d postgres -c "SELECT 1;" >nul 2>nul
if %ERRORLEVEL% neq 0 (
    echo Cannot connect to PostgreSQL
    echo Make sure PostgreSQL is running on !DB_HOST!:!DB_PORT!
    exit /b 1
)
endlocal
echo PostgreSQL connection successful
echo.

REM Drop existing database
echo Dropping existing database (if exists)...
setlocal
set PGPASSWORD=!DB_PASSWORD!
dropdb -h !DB_HOST! -U !DB_USER! -p !DB_PORT! --if-exists !DB_NAME! >nul 2>nul
endlocal
echo Database dropped
echo.

REM Create fresh database
echo Creating new database...
setlocal
set PGPASSWORD=!DB_PASSWORD!
createdb -h !DB_HOST! -U !DB_USER! -p !DB_PORT! !DB_NAME!
if %ERRORLEVEL% neq 0 (
    echo Failed to create database
    exit /b 1
)
endlocal
echo Database created: !DB_NAME!
echo.

REM Run migrations
echo Running migrations...
setlocal
set PGPASSWORD=!DB_PASSWORD!

if exist "migrations\001_initial_schema.sql" (
    echo   - Running: 001_initial_schema.sql
    psql -h !DB_HOST! -U !DB_USER! -d !DB_NAME! -f migrations/001_initial_schema.sql
    if %ERRORLEVEL% neq 0 (
        echo Migration 001 failed
        exit /b 1
    )
)

if exist "migrations\002_new_features.sql" (
    echo   - Running: 002_new_features.sql
    psql -h !DB_HOST! -U !DB_USER! -d !DB_NAME! -f migrations/002_new_features.sql
    if %ERRORLEVEL% neq 0 (
        echo Migration 002 failed
        exit /b 1
    )
)

endlocal
echo Migrations completed
echo.

REM Verify tables
echo Verifying database tables...
setlocal
set PGPASSWORD=!DB_PASSWORD!
psql -h !DB_HOST! -U !DB_USER! -d !DB_NAME! -c "\dt"
endlocal
echo.

echo Database initialization complete!
echo.
echo Database Info:
echo   Host: !DB_HOST!:!DB_PORT!
echo   Database: !DB_NAME!
echo   User: !DB_USER!
echo.
echo Ready to start the application!

endlocal

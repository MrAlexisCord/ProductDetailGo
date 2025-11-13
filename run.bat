@echo off
REM run.bat - Script to run the API application

echo Starting TechnicalTestAPI Go application...

REM Check if go is installed
go version >nul 2>&1
if %errorlevel% neq 0 (
    echo ERROR: Go is not installed or not in PATH
    echo Please install Go from https://golang.org/dl/
    echo After installation, add Go to your PATH environment variable
    pause
    exit /b 1
)

REM Check if required environment variables are set
echo Checking configuration...

REM Set default environment variables if not set
if not defined API_KEY set API_KEY=default-api-key-change-me
if not defined CORS_POLICY_NAME set CORS_POLICY_NAME=DefaultPolicy
if not defined CORS_ORIGIN set CORS_ORIGIN=*
if not defined DEFAULT_CONNECTION set DEFAULT_CONNECTION=:memory:
if not defined DB_TIMEOUT_IN_MINUTES set DB_TIMEOUT_IN_MINUTES=30

echo Environment variables configured:
echo   API_KEY=%API_KEY%
echo   CORS_ORIGIN=%CORS_ORIGIN%
echo   DEFAULT_CONNECTION=%DEFAULT_CONNECTION%

REM Generate Swagger documentation
echo Generating Swagger documentation...
call scripts\generate-docs.bat

REM Build the application first
echo Building application...
go build cmd/api/main.go
if %errorlevel% neq 0 (
    echo ERROR: Build failed
    pause
    exit /b 1
)

REM Run the application
echo Starting API server...
echo Server will be available at: http://localhost:8080
echo Swagger UI will be available at: http://localhost:8080/swagger/index.html
echo Press Ctrl+C to stop the server
echo.

go run .\cmd\api\main.go
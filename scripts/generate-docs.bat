@echo off
REM generate-docs.bat - Script to generate Swagger documentation for Windows

echo Generating Swagger documentation...

REM Check if swag is installed (simplified check)
swag version >nul 2>&1
if %errorlevel% neq 0 (
    echo Installing swag CLI...
    go install github.com/swaggo/swag/cmd/swag@latest
)

REM Generate swagger documentation
echo Running swag init...
swag init -g cmd/api/main.go -o ./docs --parseDependency --parseInternal

echo Swagger documentation generated successfully!
echo Available endpoints:
echo   - Swagger UI: http://localhost:8080/swagger/index.html
echo   - Swagger JSON: http://localhost:8080/swagger/doc.json  
echo   - API Documentation: ./docs/
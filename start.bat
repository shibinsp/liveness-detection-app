@echo off
echo Starting Liveness Detection Application...
echo.

REM Check if Docker is running
docker info >nul 2>&1
if errorlevel 1 (
    echo Error: Docker is not running. Please start Docker first.
    exit /b 1
)

REM Create .env files if they don't exist
if not exist backend\.env (
    echo Creating backend\.env from example...
    copy backend\.env.example backend\.env
    echo Please edit backend\.env and set JWT_SECRET before continuing.
)

if not exist frontend\.env (
    echo Creating frontend\.env from example...
    copy frontend\.env.example frontend\.env
)

REM Start services
echo Starting Docker containers...
docker-compose up -d

echo.
echo Waiting for services to be ready...
timeout /t 5 /nobreak >nul

REM Check if services are running
docker-compose ps | findstr "Up" >nul
if errorlevel 1 (
    echo Failed to start services. Check logs with: docker-compose logs
    exit /b 1
) else (
    echo.
    echo Application started successfully!
    echo.
    echo Frontend: http://localhost:3000
    echo Backend API: http://localhost:8080
    echo Health Check: http://localhost:8080/health
    echo.
    echo To view logs: docker-compose logs -f
    echo To stop: docker-compose down
)


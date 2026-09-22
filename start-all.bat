@echo off
title Multi-System Digital Transformation Control Center
echo ======================================================================
echo    Multi-System Digital Transformation Control Center
echo    One Dashboard to Monitor Every Digital System
echo ======================================================================
echo.
echo [1/2] Starting Golang Backend Server (Port 8080)...
start "Control Center Backend API" cmd /k "cd backend && go run ./cmd/server"

echo [2/2] Starting Vue 2 + Tailwind Frontend (Port 5173)...
start "Control Center Frontend" cmd /k "cd frontend && npm run dev"

echo.
echo Control Center is booting up!
echo - Web Dashboard:  http://localhost:5173
echo - Backend API:     http://localhost:8080/api/v1/health
echo.
pause

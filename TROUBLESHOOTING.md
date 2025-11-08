# Troubleshooting Guide

## Console Messages You're Seeing

The messages you see in the browser console are **NOT errors** with our application:

1. **LaunchDarkly client initialized** - This is a browser extension or analytics tool
2. **Failed to load resource: autotrack.studyquick** - This is from a browser extension trying to load analytics
3. **DevTools announcements** - These are just Chrome DevTools feature announcements

**These can be safely ignored** - they don't affect our application.

## Backend Not Starting

If the backend isn't responding, check:

### 1. Check if Backend Process is Running

Look for a PowerShell window that should be running the backend. It should show:
```
Server starting on port 8080
Database connection established successfully
All migrations completed successfully
```

### 2. Common Issues

**Port Already in Use:**
```bash
# Check what's using port 8080
netstat -ano | findstr :8080

# Kill the process if needed (replace PID with actual process ID)
taskkill /PID <PID> /F
```

**Database Permission Issues:**
- Make sure the `backend/data` directory exists and is writable
- Check file permissions on `liveness.db`

**Go Module Issues:**
```bash
cd backend
go mod download
go mod tidy
```

### 3. Manual Backend Start

If automatic start didn't work:

```bash
cd backend
go run main.go
```

You should see:
- Database initialization messages
- Migration completion
- Server starting message

## Frontend Not Connecting to Backend

### Check Environment Variables

Make sure `frontend/.env` contains:
```env
VITE_API_URL=http://localhost:8080
VITE_WS_URL=ws://localhost:8080
```

### Check Browser Console

Open browser DevTools (F12) and check:
- Network tab for failed requests
- Console tab for actual errors (ignore the LaunchDarkly messages)

### CORS Issues

If you see CORS errors, check `backend/.env`:
```env
CORS_ORIGIN=http://localhost:5173,http://localhost:3000
```

## Camera Access Issues

**Browser Requirements:**
- Chrome/Edge: Works on localhost
- Firefox: Works on localhost
- Safari: Requires HTTPS even on localhost

**Permissions:**
- Click "Allow" when browser asks for camera permission
- Check browser settings if camera doesn't activate

## WebSocket Connection Issues

**Check Connection:**
- Look for "WebSocket connected" message in browser console
- Check backend logs for WebSocket upgrade messages

**Common Fixes:**
- Ensure backend is running on port 8080
- Check firewall isn't blocking WebSocket connections
- Verify `VITE_WS_URL` in frontend/.env

## Still Having Issues?

1. **Check Backend Logs**: Look at the PowerShell window running backend
2. **Check Frontend Logs**: Look at the PowerShell window running frontend
3. **Check Browser Console**: Open DevTools (F12) and look for real errors
4. **Verify Ports**: Make sure ports 8080 and 5173 are not in use by other applications

## Quick Health Check

Test if services are running:

```powershell
# Backend health check
Invoke-WebRequest -Uri "http://localhost:8080/health"

# Frontend check
Invoke-WebRequest -Uri "http://localhost:5173"
```

Both should return successful responses.


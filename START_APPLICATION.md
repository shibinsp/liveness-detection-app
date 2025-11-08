# How to Start the Application and Test Eye Blink Detection

## Prerequisites

1. **Go 1.22+** installed
2. **Node.js 20+** and npm/pnpm installed
3. **Docker** (optional, for containerized deployment)

## Step 1: Set Up Environment Variables

### Backend (.env file)
Create `backend/.env` with:
```env
PORT=8080
JWT_SECRET=your-super-secret-jwt-key-minimum-256-bits-long-for-production-change-this
DATABASE_PATH=./data/liveness.db
ENVIRONMENT=development
CORS_ORIGIN=http://localhost:5173,http://localhost:3000
MAX_FRAME_SIZE=1048576
SESSION_TIMEOUT=300
```

### Frontend (.env file)
Create `frontend/.env` with:
```env
VITE_API_URL=http://localhost:8080
VITE_WS_URL=ws://localhost:8080
```

## Step 2: Start Backend

```bash
cd backend
go mod download
go run main.go
```

The backend will start on **http://localhost:8080**

## Step 3: Start Frontend (in a new terminal)

```bash
cd frontend
npm install
npm run dev
```

The frontend will start on **http://localhost:5173**

## Step 4: Test Eye Blink Detection

1. **Open browser**: Navigate to http://localhost:5173

2. **Register/Login**:
   - Create a new account or login
   - You'll be redirected to the dashboard

3. **Start Detection**:
   - Click "Start Detection" or go to the "Detect" page
   - Click the "Start Detection" button
   - **Allow camera access** when prompted by the browser

4. **Blink Detection**:
   - **Look directly at your camera**
   - **Blink naturally** - the system detects eye blinks
   - The system requires **at least 1 blink** to confirm liveness
   - More blinks = higher confidence score (up to 1.0)

5. **View Results**:
   - Real-time detection shows "real" or "fake"
   - **Blink count** is displayed in statistics
   - Confidence score increases with more blinks
   - Click "Stop Detection" to end the session

## How Eye Blink Detection Works

1. **Face Detection**: Detects your face in the video stream
2. **Eye Region Analysis**: Analyzes eye regions (left and right)
3. **Blink Tracking**: 
   - Monitors eye open/closed states
   - Tracks consecutive frames
   - Detects complete blinks (eyes closed for 3+ frames, then open)
4. **Liveness Verification**:
   - Requires **at least 1 blink** to confirm real person
   - Confidence score: 0.85 + (blink_count * 0.05)
   - Maximum confidence: 1.0

## Tips for Best Results

✅ **Good Lighting**: Ensure your face is well-lit
✅ **Direct Look**: Look directly at the camera
✅ **Natural Blinking**: Blink naturally (don't blink too fast)
✅ **Face Position**: Keep face centered in frame
✅ **Distance**: Stay 1-2 feet from camera
✅ **No Glasses**: Remove glasses if possible (for better detection)

## Troubleshooting

### Camera Not Working
- Check browser permissions (Chrome recommended)
- Ensure you're using HTTPS in production (required for camera)
- Try a different browser

### No Blinks Detected
- Improve lighting conditions
- Look directly at camera
- Blink more clearly/slowly
- Check if face is detected (bounding box should appear)

### Connection Issues
- Verify backend is running on port 8080
- Check WebSocket connection status
- Verify environment variables are correct

### Backend Errors
- Check database file permissions
- Ensure port 8080 is not in use
- Check logs for specific error messages

## Using Docker (Alternative)

If you prefer Docker:

```bash
# Create .env files first (see above)

# Start with Docker Compose
docker-compose up -d

# View logs
docker-compose logs -f

# Stop
docker-compose down
```

## API Testing

Test the backend API:

```bash
# Health check
curl http://localhost:8080/health

# Register user
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'

# Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'
```

## Next Steps

- The application now has **eye blink detection** implemented
- Blinks are tracked per session
- Liveness is confirmed when at least 1 blink is detected
- Confidence score increases with more blinks
- All detection sessions are stored in the database

Enjoy testing the eye blink detection feature! 👁️


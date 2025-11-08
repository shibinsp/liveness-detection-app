# Quick Start Guide - Eye Blink Detection

## Starting the Application

### Option 1: Using Docker Compose (Recommended)

**Windows:**
```bash
start.bat
```

**Linux/Mac:**
```bash
./start.sh
```

**Or manually:**
```bash
docker-compose up -d
```

### Option 2: Local Development

**Backend:**
```bash
cd backend
go mod download
go run main.go
```

**Frontend (in another terminal):**
```bash
cd frontend
npm install
npm run dev
```

## Using Eye Blink Detection

1. **Start the application** using one of the methods above

2. **Access the frontend:**
   - Open http://localhost:3000 in your browser
   - Or http://localhost:5173 if running locally

3. **Login/Register:**
   - Create an account or login
   - You'll be redirected to the dashboard

4. **Start Detection:**
   - Click "Start Detection" or navigate to the "Detect" page
   - Click "Start Detection" button
   - Allow camera access when prompted

5. **Blink Detection:**
   - Look directly at your camera
   - **Blink naturally** - the system will detect your eye blinks
   - The system requires at least **1 blink** to confirm liveness
   - More blinks = higher confidence score

6. **View Results:**
   - Real-time detection results show "real" or "fake"
   - Blink count is displayed in the statistics
   - Confidence score increases with more blinks detected
   - Click "Stop Detection" to end the session

## How It Works

1. **Face Detection:** The system detects your face in the video stream
2. **Eye Analysis:** It analyzes eye regions to detect open/closed states
3. **Blink Tracking:** Tracks consecutive frames to detect complete blinks
4. **Liveness Verification:** Requires at least 1 blink to confirm you're a real person

## Tips for Best Results

- ✅ Ensure good lighting
- ✅ Look directly at the camera
- ✅ Blink naturally (don't blink too fast)
- ✅ Keep your face in the center of the frame
- ✅ Remove glasses if possible (for better detection)
- ✅ Stay within 1-2 feet of the camera

## Troubleshooting

**Camera not working:**
- Check browser permissions
- Try a different browser (Chrome recommended)
- Ensure HTTPS in production (required for camera access)

**No blinks detected:**
- Ensure good lighting
- Look directly at camera
- Blink more clearly/slowly
- Check if face is detected (bounding box should appear)

**Connection issues:**
- Check if backend is running on port 8080
- Check WebSocket connection status
- Verify environment variables are set correctly

## API Endpoints

- `GET /health` - Health check
- `POST /api/v1/auth/register` - Register user
- `POST /api/v1/auth/login` - Login
- `GET /api/v1/detection/sessions` - Get detection sessions
- `GET /ws/detect` - WebSocket endpoint for real-time detection


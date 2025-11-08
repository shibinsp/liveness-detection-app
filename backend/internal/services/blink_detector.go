package services

import (
	"bytes"
	"image"
	"image/jpeg"
	"math"
	"sync"
)

// BlinkDetector tracks eye blinks across frames
type BlinkDetector struct {
	sessions map[int]*BlinkSession
	mu       sync.RWMutex
}

// BlinkSession tracks blink state for a user session
type BlinkSession struct {
	UserID          int
	FrameCount      int
	BlinksDetected  int
	EyeClosedFrames int
	LastEyeState    bool // true = open, false = closed
	EARThreshold    float64
}

// EyeState represents the state of eyes in a frame
type EyeState struct {
	LeftEyeOpen  bool
	RightEyeOpen bool
	EAR          float64 // Eye Aspect Ratio
	FaceDetected bool
	BoundingBox  *BoundingBox
}

const (
	// EAR constants for blink detection
	EAR_THRESHOLD_OPEN   = 0.25
	EAR_THRESHOLD_CLOSED = 0.20
	CONSECUTIVE_FRAMES   = 3 // Frames needed to confirm blink
)

var globalBlinkDetector *BlinkDetector
var onceBlinkDetector sync.Once

// GetBlinkDetector returns the global blink detector instance
func GetBlinkDetector() *BlinkDetector {
	onceBlinkDetector.Do(func() {
		globalBlinkDetector = &BlinkDetector{
			sessions: make(map[int]*BlinkSession),
		}
	})
	return globalBlinkDetector
}

// InitializeSession initializes blink tracking for a session
func (bd *BlinkDetector) InitializeSession(userID int) {
	bd.mu.Lock()
	defer bd.mu.Unlock()

	bd.sessions[userID] = &BlinkSession{
		UserID:       userID,
		EARThreshold: EAR_THRESHOLD_CLOSED,
		LastEyeState: true, // Start with eyes open
	}
}

// ProcessFrame analyzes a frame for eye blinks
func (bd *BlinkDetector) ProcessFrame(frameData []byte, userID int) (*EyeState, bool) {
	bd.mu.Lock()
	session, exists := bd.sessions[userID]
	if !exists {
		bd.mu.Unlock()
		bd.InitializeSession(userID)
		bd.mu.Lock()
		session = bd.sessions[userID]
	}
	bd.mu.Unlock()

	// Decode image
	img, err := jpeg.Decode(bytes.NewReader(frameData))
	if err != nil {
		return nil, false
	}

	// Detect face and eyes using simple image analysis
	eyeState := bd.detectEyes(img)

	// Update session
	bd.mu.Lock()
	session.FrameCount++
	bd.updateBlinkDetection(session, eyeState)
	blinkDetected := session.BlinksDetected > 0
	bd.mu.Unlock()

	return eyeState, blinkDetected
}

// detectEyes detects eyes in an image using simple heuristics
// In production, this would use OpenCV or ML models
func (bd *BlinkDetector) detectEyes(img image.Image) *EyeState {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Simple face detection: assume face is in center 60% of image
	faceX := int(float64(width) * 0.2)
	faceY := int(float64(height) * 0.2)
	faceWidth := int(float64(width) * 0.6)
	faceHeight := int(float64(height) * 0.6)

	// Calculate Eye Aspect Ratio (EAR) based on image analysis
	// EAR = (vertical distance between eyes) / (horizontal distance)
	// This is a simplified version - real implementation would use facial landmarks
	
	// Convert to grayscale for analysis
	gray := bd.toGrayscale(img, bounds)
	
	// Analyze eye regions (upper 40% of face, left and right halves)
	leftEyeRegion := bd.getRegion(gray, faceX+faceWidth/4, faceY+faceHeight/3, faceWidth/4, faceHeight/6)
	rightEyeRegion := bd.getRegion(gray, faceX+faceWidth/2, faceY+faceHeight/3, faceWidth/4, faceHeight/6)

	// Calculate average intensity (simplified blink detection)
	leftEyeAvg := bd.calculateAverageIntensity(leftEyeRegion)
	rightEyeAvg := bd.calculateAverageIntensity(rightEyeRegion)

	// Threshold: darker = closed, lighter = open
	// Adjust thresholds based on typical eye region intensities
	threshold := 100.0
	leftEyeOpen := leftEyeAvg > threshold
	rightEyeOpen := rightEyeAvg > threshold

	// Calculate EAR (simplified)
	ear := bd.calculateEAR(leftEyeAvg, rightEyeAvg)

	return &EyeState{
		LeftEyeOpen:  leftEyeOpen,
		RightEyeOpen: rightEyeOpen,
		EAR:          ear,
		FaceDetected: true,
		BoundingBox: &BoundingBox{
			X:      faceX,
			Y:      faceY,
			Width:  faceWidth,
			Height: faceHeight,
		},
	}
}

// toGrayscale converts image to grayscale
func (bd *BlinkDetector) toGrayscale(img image.Image, bounds image.Rectangle) [][]float64 {
	gray := make([][]float64, bounds.Dy())
	for y := 0; y < bounds.Dy(); y++ {
		gray[y] = make([]float64, bounds.Dx())
		for x := 0; x < bounds.Dx(); x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			// Convert to grayscale using luminance formula
			gray[y][x] = 0.299*float64(r>>8) + 0.587*float64(g>>8) + 0.114*float64(b>>8)
		}
	}
	return gray
}

// getRegion extracts a region from grayscale image
func (bd *BlinkDetector) getRegion(gray [][]float64, x, y, width, height int) [][]float64 {
	region := make([][]float64, height)
	for i := 0; i < height && y+i < len(gray); i++ {
		region[i] = make([]float64, width)
		for j := 0; j < width && x+j < len(gray[y+i]); j++ {
			region[i][j] = gray[y+i][x+j]
		}
	}
	return region
}

// calculateAverageIntensity calculates average intensity of a region
func (bd *BlinkDetector) calculateAverageIntensity(region [][]float64) float64 {
	if len(region) == 0 || len(region[0]) == 0 {
		return 0
	}

	sum := 0.0
	count := 0
	for _, row := range region {
		for _, val := range row {
			sum += val
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return sum / float64(count)
}

// calculateEAR calculates Eye Aspect Ratio
func (bd *BlinkDetector) calculateEAR(leftAvg, rightAvg float64) float64 {
	// Simplified EAR calculation
	// Real EAR = (vertical eye distance) / (horizontal eye distance)
	// Here we use intensity difference as a proxy
	diff := math.Abs(leftAvg - rightAvg)
	avg := (leftAvg + rightAvg) / 2.0
	if avg == 0 {
		return 0
	}
	return diff / avg
}

// updateBlinkDetection updates blink detection state
func (bd *BlinkDetector) updateBlinkDetection(session *BlinkSession, eyeState *EyeState) {
	// Check if eyes are closed
	eyesClosed := !eyeState.LeftEyeOpen && !eyeState.RightEyeOpen
	
	if eyesClosed {
		if !session.LastEyeState {
			// Eyes were already closed, increment counter
			session.EyeClosedFrames++
		} else {
			// Transition from open to closed
			session.EyeClosedFrames = 1
		}
		session.LastEyeState = false
	} else {
		// Eyes are open
		if !session.LastEyeState && session.EyeClosedFrames >= CONSECUTIVE_FRAMES {
			// Detected a complete blink (closed for enough frames, now open)
			session.BlinksDetected++
		}
		session.EyeClosedFrames = 0
		session.LastEyeState = true
	}
}

// GetBlinkCount returns the number of blinks detected for a session
func (bd *BlinkDetector) GetBlinkCount(userID int) int {
	bd.mu.RLock()
	defer bd.mu.RUnlock()
	
	session, exists := bd.sessions[userID]
	if !exists {
		return 0
	}
	return session.BlinksDetected
}

// ResetSession resets blink tracking for a session
func (bd *BlinkDetector) ResetSession(userID int) {
	bd.mu.Lock()
	defer bd.mu.Unlock()
	delete(bd.sessions, userID)
}


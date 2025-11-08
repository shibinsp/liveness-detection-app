package services

import (
	"database/sql"
	"encoding/json"
	"time"

	"liveness-backend/internal/database"
)

type DetectionService struct {
	db            *sql.DB
	blinkDetector *BlinkDetector
}

type DetectionResult struct {
	Result     string  `json:"result"`     // "real" or "fake"
	Confidence float64 `json:"confidence"`
	BoundingBox *BoundingBox `json:"bounding_box,omitempty"`
}

type BoundingBox struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

type LivenessSession struct {
	ID         int       `json:"id"`
	UserID     int       `json:"user_id"`
	Result     string    `json:"result"`
	Confidence float64   `json:"confidence"`
	Timestamp  time.Time `json:"timestamp"`
	Metadata   string    `json:"metadata,omitempty"`
}

type DetectionLog struct {
	ID               int       `json:"id"`
	SessionID        int       `json:"session_id"`
	FrameNumber      int       `json:"frame_number"`
	DetectionResult  string    `json:"detection_result"`
	ConfidenceScore  float64   `json:"confidence_score"`
	Timestamp        time.Time `json:"timestamp"`
}

func NewDetectionService(db *sql.DB) *DetectionService {
	return &DetectionService{
		db:            db,
		blinkDetector: GetBlinkDetector(),
	}
}

// ProcessFrame processes a single frame and returns detection result
// Uses eye blink detection for liveness verification
func (s *DetectionService) ProcessFrame(frameData []byte, userID int) (*DetectionResult, error) {
	// Process frame for eye blink detection
	eyeState, blinkDetected := s.blinkDetector.ProcessFrame(frameData, userID)
	
	if eyeState == nil || !eyeState.FaceDetected {
		// No face detected
		return &DetectionResult{
			Result:     "fake",
			Confidence: 0.0,
			BoundingBox: &BoundingBox{
				X:      0,
				Y:      0,
				Width:  0,
				Height: 0,
			},
		}, nil
	}

	// Determine liveness based on blink detection
	blinkCount := s.blinkDetector.GetBlinkCount(userID)
	result := "fake"
	confidence := 0.0

	// Liveness criteria:
	// - At least 1 blink detected = real person
	// - Face detected with open eyes = potentially real (lower confidence)
	// - No face or both eyes closed for too long = fake
	
	if blinkCount >= 1 {
		// Blinks detected = high confidence real person
		result = "real"
		confidence = 0.85 + float64(blinkCount)*0.05 // 0.85-1.0 based on blink count
		if confidence > 1.0 {
			confidence = 1.0
		}
	} else if eyeState.LeftEyeOpen && eyeState.RightEyeOpen {
		// Face detected, eyes open, but no blinks yet
		result = "real"
		confidence = 0.5 // Lower confidence until blink is detected
	} else if !eyeState.LeftEyeOpen && !eyeState.RightEyeOpen {
		// Both eyes closed - might be blinking or fake
		result = "real"
		confidence = 0.6 // Medium confidence during blink
	} else {
		// One eye open/closed - suspicious
		result = "fake"
		confidence = 0.3
	}

	return &DetectionResult{
		Result:      result,
		Confidence:  confidence,
		BoundingBox: eyeState.BoundingBox,
	}, nil
}

// InitializeDetectionSession initializes blink tracking for a new detection session
func (s *DetectionService) InitializeDetectionSession(userID int) {
	s.blinkDetector.InitializeSession(userID)
}

// ResetDetectionSession resets blink tracking for a session
func (s *DetectionService) ResetDetectionSession(userID int) {
	s.blinkDetector.ResetSession(userID)
}

// GetBlinkCount returns the number of blinks detected for a session
func (s *DetectionService) GetBlinkCount(userID int) int {
	return s.blinkDetector.GetBlinkCount(userID)
}

// CreateSession creates a new liveness detection session
func (s *DetectionService) CreateSession(userID int, result string, confidence float64, metadata map[string]interface{}) (int, error) {
	database.WriteLock()
	defer database.WriteUnlock()

	metadataJSON, _ := json.Marshal(metadata)

	query := `INSERT INTO liveness_sessions (user_id, result, confidence, metadata) 
	          VALUES (?, ?, ?, ?)`
	
	result, err := s.db.Exec(query, userID, result, confidence, string(metadataJSON))
	if err != nil {
		return 0, err
	}
	
	sessionID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(sessionID), nil
}

// LogDetection logs a frame detection result
func (s *DetectionService) LogDetection(sessionID, frameNumber int, result string, confidence float64) error {
	database.WriteLock()
	defer database.WriteUnlock()

	query := `INSERT INTO detection_logs (session_id, frame_number, detection_result, confidence_score) 
	          VALUES (?, ?, ?, ?)`
	
	_, err := s.db.Exec(query, sessionID, frameNumber, result, confidence)
	return err
}

// GetSessions retrieves all sessions for a user
func (s *DetectionService) GetSessions(userID int, limit, offset int) ([]LivenessSession, error) {
	query := `SELECT id, user_id, result, confidence, timestamp, metadata 
	          FROM liveness_sessions 
	          WHERE user_id = ? 
	          ORDER BY timestamp DESC 
	          LIMIT ? OFFSET ?`
	
	rows, err := s.db.Query(query, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []LivenessSession
	for rows.Next() {
		var session LivenessSession
		var metadata sql.NullString
		
		err := rows.Scan(
			&session.ID,
			&session.UserID,
			&session.Result,
			&session.Confidence,
			&session.Timestamp,
			&metadata,
		)
		if err != nil {
			return nil, err
		}
		
		if metadata.Valid {
			session.Metadata = metadata.String
		}
		
		sessions = append(sessions, session)
	}

	return sessions, nil
}

// GetSession retrieves a single session by ID
func (s *DetectionService) GetSession(sessionID, userID int) (*LivenessSession, error) {
	query := `SELECT id, user_id, result, confidence, timestamp, metadata 
	          FROM liveness_sessions 
	          WHERE id = ? AND user_id = ?`
	
	var session LivenessSession
	var metadata sql.NullString
	
	err := s.db.QueryRow(query, sessionID, userID).Scan(
		&session.ID,
		&session.UserID,
		&session.Result,
		&session.Confidence,
		&session.Timestamp,
		&metadata,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}
	
	if metadata.Valid {
		session.Metadata = metadata.String
	}
	
	return &session, nil
}

// GetSessionLogs retrieves detection logs for a session
func (s *DetectionService) GetSessionLogs(sessionID, userID int, limit, offset int) ([]DetectionLog, error) {
	// Verify session belongs to user
	_, err := s.GetSession(sessionID, userID)
	if err != nil {
		return nil, err
	}

	query := `SELECT id, session_id, frame_number, detection_result, confidence_score, timestamp 
	          FROM detection_logs 
	          WHERE session_id = ? 
	          ORDER BY frame_number ASC 
	          LIMIT ? OFFSET ?`
	
	rows, err := s.db.Query(query, sessionID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []DetectionLog
	for rows.Next() {
		var log DetectionLog
		
		err := rows.Scan(
			&log.ID,
			&log.SessionID,
			&log.FrameNumber,
			&log.DetectionResult,
			&log.ConfidenceScore,
			&log.Timestamp,
		)
		if err != nil {
			return nil, err
		}
		
		logs = append(logs, log)
	}

	return logs, nil
}


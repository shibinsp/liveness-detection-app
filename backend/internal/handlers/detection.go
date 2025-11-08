package handlers

import (
	"encoding/base64"
	"encoding/json"
	"strconv"
	"time"

	"liveness-backend/internal/services"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
)

type DetectionHandler struct {
	detectionService *services.DetectionService
	authService      *services.AuthService
}

func NewDetectionHandler(detectionService *services.DetectionService, authService *services.AuthService) *DetectionHandler {
	return &DetectionHandler{
		detectionService: detectionService,
		authService:      authService,
	}
}

type WebSocketMessage struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

type FrameMessage struct {
	Frame string `json:"frame"` // Base64 encoded JPEG
}

type DetectionResponse struct {
	Result      string                 `json:"result"`
	Confidence  float64                `json:"confidence"`
	BoundingBox *services.BoundingBox  `json:"bounding_box,omitempty"`
	FrameNumber int                    `json:"frame_number"`
}

func (h *DetectionHandler) HandleWebSocket(c *websocket.Conn) {
	// Get user ID from context (set by middleware)
	userIDInterface := c.Locals("userID")
	if userIDInterface == nil {
		c.WriteJSON(WebSocketMessage{
			Type: "error",
			Payload: map[string]interface{}{
				"message": "Unauthorized",
			},
		})
		c.Close()
		return
	}

	userID := userIDInterface.(int)
	
	var sessionID int
	var frameNumber int
	var sessionCreated bool
	var startTime time.Time
	var detectionResults []services.DetectionResult

	defer c.Close()

	// Initialize blink detection for this session
	h.detectionService.InitializeDetectionSession(userID)

	// Send welcome message
	c.WriteJSON(WebSocketMessage{
		Type: "connected",
		Payload: map[string]interface{}{
			"message": "WebSocket connected successfully. Please look at the camera and blink naturally.",
		},
	})

	startTime = time.Now()

	for {
		var msg WebSocketMessage
		if err := c.ReadJSON(&msg); err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				// Connection closed unexpectedly
			}
			break
		}

		switch msg.Type {
		case "frame":
			// Decode frame data
			var frameMsg FrameMessage
			frameData, err := json.Marshal(msg.Payload)
			if err != nil {
				c.WriteJSON(WebSocketMessage{
					Type: "error",
					Payload: map[string]interface{}{
						"message": "Invalid frame data",
					},
				})
				continue
			}

			if err := json.Unmarshal(frameData, &frameMsg); err != nil {
				c.WriteJSON(WebSocketMessage{
					Type: "error",
					Payload: map[string]interface{}{
						"message": "Failed to parse frame",
					},
				})
				continue
			}

			// Decode base64 image
			imageData, err := base64.StdEncoding.DecodeString(frameMsg.Frame)
			if err != nil {
				c.WriteJSON(WebSocketMessage{
					Type: "error",
					Payload: map[string]interface{}{
						"message": "Failed to decode image",
					},
				})
				continue
			}

			// Process frame
			result, err := h.detectionService.ProcessFrame(imageData, userID)
			if err != nil {
				c.WriteJSON(WebSocketMessage{
					Type: "error",
					Payload: map[string]interface{}{
						"message": "Failed to process frame",
					},
				})
				continue
			}

			frameNumber++
			detectionResults = append(detectionResults, *result)

			// Create session on first frame
			if !sessionCreated {
				metadata := map[string]interface{}{
					"start_time": startTime.Format(time.RFC3339),
					"total_frames": 0,
				}
				sessionID, err = h.detectionService.CreateSession(userID, result.Result, result.Confidence, metadata)
				if err == nil {
					sessionCreated = true
				}
			}

			// Log detection
			if sessionCreated {
				h.detectionService.LogDetection(sessionID, frameNumber, result.Result, result.Confidence)
			}

			// Send detection result
			c.WriteJSON(WebSocketMessage{
				Type: "detection",
				Payload: DetectionResponse{
					Result:      result.Result,
					Confidence:  result.Confidence,
					BoundingBox: result.BoundingBox,
					FrameNumber: frameNumber,
				},
			})

		case "end_session":
			// Get final blink count
			blinkCount := h.detectionService.GetBlinkCount(userID)
			
			// Finalize session
			if sessionCreated && len(detectionResults) > 0 {
				// Calculate average confidence and most common result
				var totalConfidence float64
				realCount := 0
				fakeCount := 0

				for _, r := range detectionResults {
					totalConfidence += r.Confidence
					if r.Result == "real" {
						realCount++
					} else {
						fakeCount++
					}
				}

				// Final result based on blink detection (primary) and frame analysis (secondary)
				finalResult := "fake"
				if blinkCount >= 1 {
					finalResult = "real" // Blinks detected = real person
				} else if realCount > fakeCount {
					finalResult = "real" // Face detected but no blinks
				}

				avgConfidence := totalConfidence / float64(len(detectionResults))
				// Boost confidence if blinks were detected
				if blinkCount >= 1 {
					avgConfidence = 0.85 + float64(blinkCount)*0.05
					if avgConfidence > 1.0 {
						avgConfidence = 1.0
					}
				}

				// Update session metadata
				metadata := map[string]interface{}{
					"start_time":     startTime.Format(time.RFC3339),
					"end_time":       time.Now().Format(time.RFC3339),
					"total_frames":   len(detectionResults),
					"real_count":     realCount,
					"fake_count":     fakeCount,
					"blink_count":    blinkCount,
					"avg_confidence": avgConfidence,
				}

				// Update session with final result
				c.WriteJSON(WebSocketMessage{
					Type: "session_complete",
					Payload: map[string]interface{}{
						"session_id":  sessionID,
						"result":      finalResult,
						"confidence":  avgConfidence,
						"blink_count": blinkCount,
						"metadata":    metadata,
					},
				})
			}

			// Reset detection session
			h.detectionService.ResetDetectionSession(userID)
			return

		default:
			c.WriteJSON(WebSocketMessage{
				Type: "error",
				Payload: map[string]interface{}{
					"message": "Unknown message type",
				},
			})
		}
	}
}

func (h *DetectionHandler) GetSessions(c *fiber.Ctx) error {
	userID := c.Locals("userID").(int)

	limit := 10
	offset := 0

	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	if offsetStr := c.Query("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	sessions, err := h.detectionService.GetSessions(userID, limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve sessions",
		})
	}

	return c.JSON(fiber.Map{
		"sessions": sessions,
		"limit":    limit,
		"offset":   offset,
	})
}

func (h *DetectionHandler) GetSession(c *fiber.Ctx) error {
	userID := c.Locals("userID").(int)
	sessionID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid session ID",
		})
	}

	session, err := h.detectionService.GetSession(sessionID, userID)
	if err != nil {
		if err.Error() == "sql: no rows in result set" {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "Session not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve session",
		})
	}

	return c.JSON(session)
}

func (h *DetectionHandler) GetSessionLogs(c *fiber.Ctx) error {
	userID := c.Locals("userID").(int)
	sessionID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid session ID",
		})
	}

	limit := 100
	offset := 0

	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 1000 {
			limit = l
		}
	}

	if offsetStr := c.Query("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	logs, err := h.detectionService.GetSessionLogs(sessionID, userID, limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve logs",
		})
	}

	return c.JSON(fiber.Map{
		"logs":   logs,
		"limit":  limit,
		"offset": offset,
	})
}


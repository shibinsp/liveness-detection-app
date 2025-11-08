import { useEffect, useRef, useState, useCallback } from 'react'
import { useCamera } from '../hooks/useCamera'
import { useWebSocket } from '../hooks/useWebSocket'
import { useDetectionStore } from '../stores/detectionStore'
import VideoStream from '../components/VideoStream'
import Button from '../components/Button'

export default function LivenessDetection() {
  const { videoRef, isActive, error: cameraError, startCamera, stopCamera, captureFrame } = useCamera()
  const { isConnected, sendMessage, onMessage, connect, disconnect } = useWebSocket('/ws/detect')
  const { isDetecting, currentResult, setIsDetecting, setCurrentResult, reset } = useDetectionStore()
  const [error, setError] = useState<string | null>(null)
  const frameIntervalRef = useRef<number | null>(null)
  const [stats, setStats] = useState({ real: 0, fake: 0, total: 0 })

  useEffect(() => {
    const handleMessage = (message: any) => {
      switch (message.type) {
        case 'connected':
          console.log('WebSocket connected:', message.payload)
          break
        case 'detection':
          const detection = message.payload
          setCurrentResult(detection)
          setStats((prev) => ({
            real: detection.result === 'real' ? prev.real + 1 : prev.real,
            fake: detection.result === 'fake' ? prev.fake + 1 : prev.fake,
            total: prev.total + 1,
          }))
          break
        case 'session_complete':
          console.log('Session complete:', message.payload)
          if (message.payload.blink_count !== undefined) {
            setBlinkCount(message.payload.blink_count)
          }
          stopDetection()
          break
        case 'error':
          setError(message.payload.message)
          break
      }
    }
    onMessage(handleMessage)
  }, [onMessage, setCurrentResult, stopDetection])

  const stopDetection = useCallback(() => {
    setIsDetecting(false)

    if (frameIntervalRef.current !== null) {
      clearInterval(frameIntervalRef.current)
      frameIntervalRef.current = null
    }

    if (isConnected) {
      sendMessage('end_session', {})
      disconnect()
    }

    stopCamera()
  }, [isConnected, sendMessage, disconnect, stopCamera])

  const startDetection = useCallback(async () => {
    setError(null)
    reset()
    setStats({ real: 0, fake: 0, total: 0 })
    setBlinkCount(0)

    try {
      // Start camera
      await startCamera()

      // Wait for camera to be ready
      await new Promise((resolve) => setTimeout(resolve, 500))

      // Connect WebSocket and wait for connection
      try {
        await connect()
        setIsDetecting(true)

        // Small delay to ensure connection is fully established
        await new Promise((resolve) => setTimeout(resolve, 100))

        // Start sending frames
        frameIntervalRef.current = window.setInterval(() => {
          if (!isActive || !isConnected) {
            return
          }

          const frameData = captureFrame()
          if (frameData) {
            // Remove data:image/jpeg;base64, prefix
            const base64Data = frameData.split(',')[1]
            sendMessage('frame', { frame: base64Data })
          }
        }, 100) // Send frame every 100ms (10 FPS)
      } catch (err) {
        setError('Failed to connect to detection service. Please try again.')
        stopDetection()
      }
    } catch (err) {
      setError('Failed to start camera. Please check permissions.')
      stopDetection()
    }
  }, [startCamera, connect, isActive, isConnected, captureFrame, sendMessage, stopDetection, reset])

  useEffect(() => {
    return () => {
      if (frameIntervalRef.current !== null) {
        clearInterval(frameIntervalRef.current)
      }
      disconnect()
      stopCamera()
    }
  }, [disconnect, stopCamera])

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="text-3xl font-bold">Liveness Detection</h1>
        <div className="flex gap-4">
          {!isDetecting ? (
            <Button onClick={startDetection} disabled={!isActive && !cameraError}>
              Start Detection
            </Button>
          ) : (
            <Button variant="destructive" onClick={stopDetection}>
              Stop Detection
            </Button>
          )}
        </div>
      </div>

      {cameraError && (
        <div className="p-4 bg-destructive/10 text-destructive rounded-md">
          Camera Error: {cameraError}
        </div>
      )}

      {error && (
        <div className="p-4 bg-destructive/10 text-destructive rounded-md">
          {error}
        </div>
      )}

      <div className="grid md:grid-cols-2 gap-6">
        <div>
          <h2 className="text-xl font-semibold mb-4">Video Stream</h2>
          <VideoStream
            videoRef={videoRef}
            boundingBox={currentResult?.bounding_box}
            className="bg-black rounded-lg"
          />
          <div className="mt-4 text-sm text-muted-foreground">
            Status: {isActive ? 'Camera Active' : 'Camera Inactive'} |{' '}
            {isConnected ? 'Connected' : 'Disconnected'}
          </div>
        </div>

        <div>
          <h2 className="text-xl font-semibold mb-4">Detection Results</h2>
          {currentResult ? (
            <div className="space-y-4">
              <div className="p-4 border rounded-lg">
                <div className="flex items-center justify-between mb-2">
                  <span className="font-medium">Result:</span>
                  <span
                    className={`px-3 py-1 rounded font-medium ${
                      currentResult.result === 'real'
                        ? 'bg-green-100 text-green-800'
                        : 'bg-red-100 text-red-800'
                    }`}
                  >
                    {currentResult.result.toUpperCase()}
                  </span>
                </div>
                <div className="flex items-center justify-between mb-2">
                  <span className="font-medium">Confidence:</span>
                  <span className="text-lg font-semibold">
                    {(currentResult.confidence * 100).toFixed(1)}%
                  </span>
                </div>
                <div className="flex items-center justify-between">
                  <span className="font-medium">Frame:</span>
                  <span>{currentResult.frame_number}</span>
                </div>
              </div>

              <div className="p-4 border rounded-lg">
                <h3 className="font-medium mb-2">Session Statistics</h3>
                <div className="space-y-2 text-sm">
                  <div className="flex justify-between">
                    <span>Total Frames:</span>
                    <span className="font-medium">{stats.total}</span>
                  </div>
                  <div className="flex justify-between">
                    <span>Real Detections:</span>
                    <span className="font-medium text-green-600">{stats.real}</span>
                  </div>
                  <div className="flex justify-between">
                    <span>Fake Detections:</span>
                    <span className="font-medium text-red-600">{stats.fake}</span>
                  </div>
                  <div className="flex justify-between">
                    <span>Blinks Detected:</span>
                    <span className="font-medium text-blue-600">
                      {blinkCount}
                    </span>
                  </div>
                  {stats.total > 0 && (
                    <div className="flex justify-between pt-2 border-t">
                      <span>Real Percentage:</span>
                      <span className="font-medium">
                        {((stats.real / stats.total) * 100).toFixed(1)}%
                      </span>
                    </div>
                  )}
                </div>
              </div>
            </div>
          ) : (
            <div className="p-8 border rounded-lg text-center text-muted-foreground">
              {isDetecting
                ? 'Processing frames...'
                : 'Start detection to see results here'}
            </div>
          )}
        </div>
      </div>
    </div>
  )
}


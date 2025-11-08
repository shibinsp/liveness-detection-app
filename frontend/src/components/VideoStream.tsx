import { useEffect, useRef } from 'react'

interface VideoStreamProps {
  videoRef: React.RefObject<HTMLVideoElement>
  boundingBox?: {
    x: number
    y: number
    width: number
    height: number
  }
  className?: string
}

export default function VideoStream({ videoRef, boundingBox, className }: VideoStreamProps) {
  const canvasRef = useRef<HTMLCanvasElement>(null)

  useEffect(() => {
    if (!videoRef.current || !canvasRef.current || !boundingBox) {
      return
    }

    const video = videoRef.current
    const canvas = canvasRef.current
    const ctx = canvas.getContext('2d')
    if (!ctx) return

    const draw = () => {
      if (video.readyState === video.HAVE_ENOUGH_DATA) {
        canvas.width = video.videoWidth
        canvas.height = video.videoHeight

        // Draw video frame
        ctx.drawImage(video, 0, 0, canvas.width, canvas.height)

        // Draw bounding box
        if (boundingBox) {
          ctx.strokeStyle = boundingBox.width > 0 ? '#10b981' : '#ef4444'
          ctx.lineWidth = 3
          ctx.strokeRect(
            (boundingBox.x / video.videoWidth) * canvas.width,
            (boundingBox.y / video.videoHeight) * canvas.height,
            (boundingBox.width / video.videoWidth) * canvas.width,
            (boundingBox.height / video.videoHeight) * canvas.height
          )
        }
      }
      requestAnimationFrame(draw)
    }

    draw()
  }, [videoRef, boundingBox])

  return (
    <div className={`relative ${className}`}>
      <video
        ref={videoRef}
        autoPlay
        playsInline
        muted
        className="w-full h-auto rounded-lg"
        style={{ transform: 'scaleX(-1)' }}
      />
      {boundingBox && (
        <canvas
          ref={canvasRef}
          className="absolute top-0 left-0 w-full h-full pointer-events-none rounded-lg"
        />
      )}
    </div>
  )
}


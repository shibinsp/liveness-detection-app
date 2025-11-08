import { create } from 'zustand'

interface BoundingBox {
  x: number
  y: number
  width: number
  height: number
}

interface DetectionResult {
  result: 'real' | 'fake'
  confidence: number
  bounding_box?: BoundingBox
  frame_number: number
  blink_count?: number
}

interface DetectionState {
  isDetecting: boolean
  currentResult: DetectionResult | null
  sessionId: number | null
  results: DetectionResult[]
  setIsDetecting: (isDetecting: boolean) => void
  setCurrentResult: (result: DetectionResult | null) => void
  setSessionId: (sessionId: number | null) => void
  addResult: (result: DetectionResult) => void
  reset: () => void
}

export const useDetectionStore = create<DetectionState>((set) => ({
  isDetecting: false,
  currentResult: null,
  sessionId: null,
  results: [],
  setIsDetecting: (isDetecting) => set({ isDetecting }),
  setCurrentResult: (result) => set({ currentResult: result }),
  setSessionId: (sessionId) => set({ sessionId }),
  addResult: (result) =>
    set((state) => ({
      results: [...state.results, result],
      currentResult: result,
    })),
  reset: () =>
    set({
      isDetecting: false,
      currentResult: null,
      sessionId: null,
      results: [],
    }),
}))


'use client'

import React, { useRef, useEffect, useState } from 'react'

interface Point {
  x: number
  y: number
}

export interface SnipOverlayProps {
  onCapture?: (x1: number, y1: number, x2: number, y2: number) => void
  onCancel?: () => void
}

export const SnipOverlay: React.FC<SnipOverlayProps> = ({
  onCapture,
  onCancel,
}) => {
  const canvasRef = useRef<HTMLCanvasElement>(null)
  const [isDrawing, setIsDrawing] = useState(false)
  const [startPoint, setStartPoint] = useState<Point | null>(null)

  useEffect(() => {
    const canvas = canvasRef.current
    if (!canvas) return

    canvas.width = window.innerWidth
    canvas.height = window.innerHeight

    const handleMouseDown = (e: MouseEvent) => {
      setIsDrawing(true)
      setStartPoint({ x: e.clientX, y: e.clientY })
    }

    const handleMouseMove = (e: MouseEvent) => {
      if (!isDrawing || !startPoint) return

      // Redraw canvas with current selection
      const ctx = canvas.getContext('2d')
      if (!ctx) return

      ctx.clearRect(0, 0, canvas.width, canvas.height)

      // Semi-transparent overlay
      ctx.fillStyle = 'rgba(0, 0, 0, 0.5)'
      ctx.fillRect(0, 0, canvas.width, canvas.height)

      // Highlight selected area
      const x1 = Math.min(startPoint.x, e.clientX)
      const y1 = Math.min(startPoint.y, e.clientY)
      const x2 = Math.max(startPoint.x, e.clientX)
      const y2 = Math.max(startPoint.y, e.clientY)

      ctx.clearRect(x1, y1, x2 - x1, y2 - y1)
      ctx.strokeStyle = '#3b82f6'
      ctx.lineWidth = 2
      ctx.setLineDash([5, 5])
      ctx.strokeRect(x1, y1, x2 - x1, y2 - y1)
      ctx.setLineDash([])

      // Display dimensions
      ctx.fillStyle = '#ffffff'
      ctx.font = '12px monospace'
      ctx.fillText(`${x2 - x1} × ${y2 - y1}`, x2 + 5, y1 - 5)
    }

    const handleMouseUp = (e: MouseEvent) => {
      if (!startPoint) return

      setIsDrawing(false)
      const x1 = Math.min(startPoint.x, e.clientX)
      const y1 = Math.min(startPoint.y, e.clientY)
      const x2 = Math.max(startPoint.x, e.clientX)
      const y2 = Math.max(startPoint.y, e.clientY)

      if (onCapture && x2 - x1 > 10 && y2 - y1 > 10) {
        onCapture(x1, y1, x2, y2)
      }

      reset()
    }

    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        reset()
        if (onCancel) onCancel()
      }
    }

    canvas.addEventListener('mousedown', handleMouseDown)
    canvas.addEventListener('mousemove', handleMouseMove)
    canvas.addEventListener('mouseup', handleMouseUp)
    window.addEventListener('keydown', handleKeyDown)

    return () => {
      canvas.removeEventListener('mousedown', handleMouseDown)
      canvas.removeEventListener('mousemove', handleMouseMove)
      canvas.removeEventListener('mouseup', handleMouseUp)
      window.removeEventListener('keydown', handleKeyDown)
    }
  }, [isDrawing, startPoint, onCapture, onCancel])

  const reset = () => {
    setIsDrawing(false)
    setStartPoint(null)

    if (canvasRef.current) {
      const ctx = canvasRef.current.getContext('2d')
      if (ctx) {
        ctx.clearRect(0, 0, canvasRef.current.width, canvasRef.current.height)
      }
    }
  }

  return (
    <canvas
      ref={canvasRef}
      className="fixed inset-0 cursor-crosshair"
      style={{
        zIndex: 9999,
      }}
    />
  )
}

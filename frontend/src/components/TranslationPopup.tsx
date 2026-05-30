'use client'

import React, { useEffect, useState } from 'react'

export interface TranslationPopupProps {
  x: number
  y: number
  text: string
  translation: string
  sourceLanguage?: string
  targetLanguage?: string
  onClose?: () => void
}

export const TranslationPopup: React.FC<TranslationPopupProps> = ({
  x,
  y,
  text,
  translation,
  sourceLanguage = 'English',
  targetLanguage = 'Vietnamese',
  onClose,
}) => {
  const [position, setPosition] = useState({ top: y, left: x })

  useEffect(() => {
    // Adjust position to keep popup within viewport
    const popup = document.getElementById('translation-popup')
    if (popup) {
      const rect = popup.getBoundingClientRect()
      let adjustedX = x
      let adjustedY = y

      if (rect.right > window.innerWidth) {
        adjustedX = window.innerWidth - rect.width - 10
      }

      if (rect.bottom > window.innerHeight) {
        adjustedY = window.innerHeight - rect.height - 10
      }

      setPosition({ top: adjustedY, left: adjustedX })
    }

    // Auto-dismiss after 5 seconds
    if (onClose) {
      const timer = setTimeout(onClose, 5000)
      return () => clearTimeout(timer)
    }
  }, [x, y, onClose])

  return (
    <div
      id="translation-popup"
      className="fixed bg-slate-900 border-2 border-blue-500 rounded-lg shadow-2xl p-4 max-w-sm pointer-events-auto z-10000"
      style={{
        top: `${position.top}px`,
        left: `${position.left}px`,
      }}
    >
      {/* Header with close button */}
      <div className="flex justify-between items-center mb-3 pb-2 border-b border-slate-700">
        <span className="text-xs font-medium text-gray-400">
          {sourceLanguage} → {targetLanguage}
        </span>
        <button
          onClick={onClose}
          className="text-gray-400 hover:text-white text-lg leading-none"
        >
          ✕
        </button>
      </div>

      {/* Original Text */}
      <div className="mb-3">
        <p className="text-xs text-gray-500 mb-1">Original:</p>
        <p className="text-sm text-gray-300 bg-slate-800 p-2 rounded max-h-20 overflow-y-auto">
          {text}
        </p>
      </div>

      {/* Translation */}
      <div className="mb-2">
        <p className="text-xs text-gray-500 mb-1">Translation:</p>
        <p className="text-sm font-semibold text-white bg-gradient-to-r from-blue-600 to-blue-700 p-2 rounded max-h-20 overflow-y-auto">
          {translation}
        </p>
      </div>

      {/* Copy Button */}
      <button
        onClick={() => {
          navigator.clipboard.writeText(translation)
        }}
        className="w-full mt-2 text-xs bg-slate-700 hover:bg-slate-600 text-white py-1 px-2 rounded transition"
      >
        Copy Translation
      </button>
    </div>
  )
}

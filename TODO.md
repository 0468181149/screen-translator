# 📋 PROJECT TODO TRACKER

## Phase 1: Infrastructure ✅ COMPLETE

- [x] Wails v3 project initialization
- [x] Go backend structure with proper modules
- [x] Next.js 14 frontend scaffold
- [x] React 18 + TailwindCSS setup
- [x] IPC bindings (26 methods)
- [x] Hardware detection module
- [x] Model recommendation algorithm
- [x] Dashboard UI component
- [x] SnipOverlay component structure
- [x] TranslationPopup component structure
- [x] Comprehensive documentation

**Status**: ✅ 100% Complete
**Duration**: 1-2 hours
**Next**: Phase 2

---

## Phase 2: Screen Capture ⏳ NEXT

### Hotkey Setup
- [ ] Add gohook library to go.mod
- [ ] Implement global hotkey listener in main.go
- [ ] Handle Alt+Q trigger event
- [ ] Show snip window on hotkey press

### Screen Capture UI
- [ ] Create snip window configuration in wails.json
- [ ] Make window full-screen and transparent
- [ ] Implement mouse down/move/up detection in SnipOverlay
- [ ] Draw selection rectangle with dashed border
- [ ] Display dimensions while dragging
- [ ] Cancel on ESC key

### Screenshot Capture
- [ ] Create internal/capture/capture.go module
- [ ] Implement platform-specific capture:
  - [ ] Windows: Use GDI or Windows API
  - [ ] macOS: Use Cocoa/CGImage
- [ ] Crop image to selection coordinates
- [ ] Save to temporary file
- [ ] Handle image cleanup

### Backend Integration
- [ ] Complete CaptureScreenRegion() in app.go
- [ ] Connect frontend coordinates to capture function
- [ ] Return image file path to frontend
- [ ] Handle errors gracefully

**Estimated Duration**: 5-7 days
**Prerequisites**: Phase 1 complete

---

## Phase 3: OCR & Local AI ⏳ PLANNED

### Native OCR Integration
- [ ] Windows: Implement Windows.Media.Ocr API
  - [ ] Load WinRT libraries
  - [ ] Create OCR engine
  - [ ] Extract text from image
- [ ] macOS: Implement Vision Framework
  - [ ] Setup Objective-C bridging
  - [ ] Use VNRecognizeTextRequest
  - [ ] Parse results
- [ ] Linux: Fallback to Tesseract
  - [ ] Integrate gosseract package
  - [ ] Handle OCR output

### Ollama Integration
- [ ] Create Ollama client wrapper
- [ ] Implement health check function
- [ ] Add model listing capability
- [ ] Create inference pipeline
- [ ] Handle streaming responses

### Translation Context
- [ ] Build semantic prompts
- [ ] Implement image hashing cache
- [ ] Avoid redundant LLM calls
- [ ] Handle context window limits
- [ ] Optimize performance

### AI Response Handling
- [ ] Parse LLM output
- [ ] Extract translation text
- [ ] Format for display
- [ ] Cache results
- [ ] Error handling

**Estimated Duration**: 5-7 days
**Prerequisites**: Phase 2 complete

---

## Phase 4: UI Polish & Automation ⏳ PLANNED

### Result Display
- [ ] Refine TranslationPopup positioning
- [ ] Implement auto-dismiss timer
- [ ] Add copy-to-clipboard button
- [ ] Show source/target language
- [ ] Make popup themeable

### Click-Through Mode
- [ ] Configure overlay mouse transparency
- [ ] Test game/application interaction
- [ ] Verify accessibility layer
- [ ] Handle edge cases

### Model Auto-Download
- [ ] Create model download UI
- [ ] Implement HuggingFace API integration
- [ ] Add progress bar/indicators
- [ ] Handle download errors
- [ ] Verify model checksums

### Progress & Status
- [ ] Real-time status display
- [ ] Loading indicators
- [ ] Error notifications
- [ ] System notifications

### Window Management
- [ ] System tray integration
- [ ] Window minimize/maximize
- [ ] Settings panel
- [ ] Language selection UI

**Estimated Duration**: 3-5 days
**Prerequisites**: Phase 3 complete

---

## Phase 5: Security & Production ⏳ PLANNED

### License System
- [ ] Generate RSA key pair (server-side)
- [ ] Create license file format
- [ ] Implement RSA signature verification
- [ ] Test offline validation
- [ ] Create license generator tool

### HWID Implementation
- [ ] Enhance HWID generation
- [ ] Bind to motherboard serial
- [ ] Bind to CPU identifier
- [ ] Make spoofing-resistant
- [ ] Store securely

### Quota Management
- [ ] Create quota persistence layer
- [ ] Track daily scan count
- [ ] Reset quota at midnight
- [ ] Enforce 50 scan limit (free)
- [ ] Unlock with license key

### Code Obfuscation
- [ ] Minify frontend code
- [ ] Obfuscate Go binary
- [ ] Strip debug symbols
- [ ] Enable UPX compression
- [ ] Test binary size

### Production Build
- [ ] Build for macOS (Intel + ARM64)
- [ ] Build for Windows (x86 + x64)
- [ ] Create installer
- [ ] Add codesigning
- [ ] Test on clean systems

### Testing & Quality
- [ ] End-to-end testing
- [ ] Security audit
- [ ] Performance profiling
- [ ] Cross-platform testing
- [ ] Documentation review

**Estimated Duration**: 5-7 days
**Prerequisites**: Phase 4 complete

---

## Performance Targets

- [ ] App memory < 50MB idle
- [ ] Translation latency < 2 seconds
- [ ] Model loading < 5 seconds
- [ ] Hotkey response time < 100ms
- [ ] UI responsiveness 60 FPS
- [ ] Binary size < 100MB
- [ ] Startup time < 2 seconds

---

## Known Issues & Notes

### Current Known Issues
- None at Phase 1 completion

### Potential Challenges
- [ ] Implement cross-platform screenshot
- [ ] Optimize for low-end hardware
- [ ] Handle large models (8GB+)
- [ ] Deal with screen scaling
- [ ] Support multiple monitors

### Optimization Notes
- Consider lazy-loading heavy components
- Cache model once loaded
- Use GPU acceleration when available
- Profile memory usage
- Minimize network calls

---

## Completed Tasks Summary

✅ **Phase 1: Infrastructure (100%)**
- Total tasks: 11
- Completed: 11
- Pending: 0
- Progress: 100%

⏳ **Phase 2-5: Future Phases**
- Total planned tasks: ~85
- Completed: 0
- Estimated remaining time: 4 weeks
- On track: Yes

---

**Last Updated**: 2025-05-30
**Project Phase**: 1/5 (Infrastructure Complete)
**Next Action**: Install prerequisites and start Phase 2 when ready

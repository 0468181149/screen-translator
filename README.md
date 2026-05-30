# Screen Translator - Offline AI-Powered Screen Translation

A lightweight desktop application that captures screen regions and translates text in real-time using local AI models. Built with Wails, Go, Next.js, and Ollama.

## 🎯 Features

- **Offline Operation**: No internet required after initial setup
- **Privacy-First**: All processing happens locally on your device
- **Screen Capture**: Global hotkey (Alt+Q) to capture any screen region
- **Local OCR**: Native OS OCR (Windows/macOS) for text extraction
- **AI Translation**: Local LLM inference with Ollama
- **Smart Model Selection**: Auto-recommends models based on hardware
- **System Tray**: Runs silently in background
- **Freemium Licensing**: 50 free scans/day with optional Pro license

## 📋 Tech Stack

| Layer | Technology |
|-------|-----------|
| **Desktop Framework** | Wails v3 |
| **Backend** | Go (Golang) |
| **Frontend** | Next.js 14 + React + TailwindCSS |
| **AI Inference** | Ollama + GGUF models |
| **Security** | RSA-based offline licensing |

## 🛠️ Prerequisites & Installation

### System Requirements

- **macOS 11+** or **Windows 10/11**
- **Go 1.21+** - [Download](https://golang.org/dl)
- **Node.js 18+** - [Download](https://nodejs.org)
- **Wails CLI** - [Install](https://wails.io/docs/gettingstarted/installation)
- **Ollama** - [Download](https://ollama.ai)
- **Git** (recommended)

### Step 1: Install Prerequisites

#### macOS
```bash
# Install Homebrew
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"

# Install tools
brew install go node
go install github.com/wailsapp/wails/v3/cmd/wails@latest
brew install ollama

# Verify
go version && node --version && npm --version && wails version
```

#### Windows
```bash
# Using Scoop
scoop install go nodejs ollama
go install github.com/wailsapp/wails/v3/cmd/wails@latest

# Verify
go version && node --version && npm --version && wails version
```

### Step 2: Install Project Dependencies

```bash
cd /Users/quandn/workspaces/Web/screen-translator

# Frontend dependencies
npm install

# Go dependencies
cd src-wails && go mod download && cd ..
```

### Step 3: Set Up Ollama

```bash
# Terminal 1: Start Ollama service (keep running)
ollama serve

# Terminal 2: Download a model
ollama pull llama2
# Or for faster testing:
ollama pull mistral
```

## 📁 Project Structure

```
screen-translator/
├── src/                          # Next.js Frontend
│   ├── app/                      # Dashboard page
│   ├── components/               # React components (SnipOverlay, TranslationPopup)
│   └── styles/                   # Tailwind CSS
├── src-wails/                    # Go Backend
│   ├── main.go                   # Application entry point
│   ├── app.go                    # IPC bindings and business logic
│   └── internal/
│       ├── hardware/             # Hardware detection & model recommendation
│       ├── ocr/                  # Text extraction from images
│       ├── ai/                   # Ollama integration & local inference
│       └── security/             # HWID generation & license verification
├── package.json                  # Frontend dependencies
├── go.mod                        # Go dependencies
├── vite.config.ts               # Vite build config
├── tailwind.config.ts           # TailwindCSS config
└── tsconfig.json                # TypeScript config
```

## 🚀 Getting Started

### 1. Install Dependencies

```bash
cd screen-translator

# Install Go dependencies
go mod download

# Install Node.js dependencies
npm install
```

### 2. Set Up Ollama

```bash
# Install Ollama from https://ollama.ai
# Pull a model (e.g., llama2 for testing)
ollama pull llama2
ollama serve  # Keep running in background
```

### 3. Development Mode

```bash
# Frontend development server
npm run dev

# Or build frontend and run with Wails
npm run build
wails dev
```

### 4. Production Build

```bash
# Build for macOS and Windows
npm run build:wails:prod
```

## 📋 Development Roadmap (5 Weeks)

### Week 1: Core Infrastructure
- [x] Initialize Wails v3 project
- [ ] Set up Go-Next.js IPC bindings
- [ ] Create hardware detection module
- [ ] Build Dashboard UI

### Week 2: Screen Capture
- [ ] Global hotkey listener (Alt+Q)
- [ ] Full-screen transparent overlay
- [ ] Mouse drag region selection
- [ ] Screenshot capture and crop

### Week 3: OCR & AI
- [ ] Windows OCR API integration
- [ ] macOS Vision Framework integration
- [ ] Ollama connection and model management
- [ ] Image hashing cache

### Week 4: UI Polish
- [ ] Floating result tooltip
- [ ] Click-through mode for overlays
- [ ] Model download from HuggingFace
- [ ] Progress indicators

### Week 5: Security & Packaging
- [ ] HWID generation and licensing
- [ ] RSA offline license verification
- [ ] Daily quota enforcement
- [ ] Production build and obfuscation

## 🧠 Hardware-Based Model Recommendation

The app automatically selects the best model based on your system:

| VRAM | Recommended Model | Context | Device |
|------|------------------|---------|--------|
| < 2GB | Gemma-2B-Instruct-Q4_K_M | 256 | CPU/NPU |
| 2-4GB | Qwen2.5-1.5B-Instruct | 512 | CPU |
| 4-6GB | Phi-3-mini-4K-Instruct | 4K | GPU |
| 6-12GB | Gemma-7B-Q4 | 8K | GPU |
| > 12GB | Llama-3-8B-Instruct-Q4_K_M | 8K | GPU |

## 🔒 Security & Licensing

### Offline License Validation
- RSA Public Key embedded in binary
- HWID generated from motherboard serial + CPU info
- License verified without internet connection

### Free Tier Limits
- 50 scans per day
- Full translation quality
- Offline operation

### Pro License
- Unlimited scans
- Priority model loading
- Future feature access

## 🚀 Development

### Running in Development

Open 3 terminals:

**Terminal 1: Start Ollama (background service)**
```bash
ollama serve
```

**Terminal 2: Frontend dev server (with hot reload)**
```bash
npm run dev
```

**Terminal 3: Backend + Wails bridge**
```bash
wails dev
```

### Making Changes

**Frontend Changes** (React/Next.js):
- Edit: `src/app/page.tsx`, `src/components/*.tsx`
- Auto-refresh via Vite hot reload
- No restart needed

**Backend Changes** (Go):
- Edit: `src-wails/app.go`, `internal/*/*.go`
- Press `R` in wails dev terminal to reload
- Or restart with `Ctrl+C` then `wails dev`

### Building for Production

```bash
npm run build:wails:prod
# Output: build/bin/screen-translator.app (macOS) or .exe (Windows)
```

## 📋 Development Roadmap (5 Phases)

### ✅ Phase 1: Infrastructure (COMPLETE)
- [x] Wails v3 + Go backend
- [x] Next.js 14 + React frontend
- [x] IPC bindings (26 methods)
- [x] Hardware detection module
- [x] Dashboard UI & model recommendation

### ⏳ Phase 2: Screen Capture (NEXT - 5-7 days)
- [ ] Global hotkey listener (Alt+Q)
- [ ] Full-screen transparent overlay
- [ ] Mouse drag region selection
- [ ] Screenshot capture & crop
- [ ] Temporary file handling

### ⏳ Phase 3: OCR & Local AI (5-7 days)
- [ ] Windows/macOS native OCR integration
- [ ] Ollama API client
- [ ] Image hashing cache
- [ ] Context-aware translation

### ⏳ Phase 4: UI Polish & Automation (3-5 days)
- [ ] Result tooltip refinement
- [ ] Model auto-download
- [ ] Progress indicators
- [ ] Window management

### ⏳ Phase 5: Security & Packaging (5-7 days)
- [ ] RSA license verification
- [ ] Daily quota enforcement
- [ ] Binary obfuscation
- [ ] Production build optimization

## 💻 Common Commands

```bash
# Development
npm run dev                      # Frontend dev server
wails dev                        # Backend + Wails
wails dev -loglevel debug        # With debug logs

# Building
npm run build                    # Build frontend only
wails build                      # Build production
wails build -production -platform darwin -platform windows

# Code Quality
go fmt ./...                     # Format Go code
npm run lint                     # Lint TypeScript
npx prettier --write "src/**/*.{ts,tsx,jsx,css}"  # Format React

# Debugging
curl http://localhost:11434/api/tags  # Check Ollama
# Press F12 in Wails window for DevTools
```

## 🔗 Go ↔ React Communication

### Calling Go from React
```typescript
// In React component
const result = await window.go.main.App.GetHardwareInfo()
console.log(result)
```

### Exposing Go Functions
```go
// In src-wails/app.go
func (a *App) MyFunction(arg string) string {
    return "result"
}
// Automatically exposed to frontend
```

### Testing IPC Binding
```javascript
// In browser console (F12)
window.go.main.App.GetHardwareInfo().then(console.log)
```

## 🐛 Troubleshooting

| Issue | Solution |
|-------|----------|
| **Ollama not connecting** | Run `curl http://localhost:11434/api/tags` to verify |
| **Port 5173 in use** | Kill process or use different port |
| **Frontend not updating** | Ensure `npm run dev` is running |
| **Go changes not reflecting** | Press `R` in wails dev terminal |
| **Build errors** | Run `go clean -cache && npm run build:wails:prod` |

## 📝 Project Structure Details

### Frontend (`src/`)
- `app/page.tsx` - Dashboard with hardware detection
- `components/SnipOverlay.tsx` - Screen capture overlay
- `components/TranslationPopup.tsx` - Translation tooltip

### Backend (`src-wails/`)
- `main.go` - Application entry point
- `app.go` - IPC bindings exposed to frontend
- `internal/hardware/` - CPU/GPU/RAM detection
- `internal/ocr/` - Windows/macOS/Linux OCR wrappers
- `internal/ai/` - Ollama integration
- `internal/security/` - HWID & license verification

## 📄 License

This project uses a Freemium licensing model with offline validation.

---

**Current Status**: 🚧 Phase 1/5 Complete - Ready for Phase 2 Development

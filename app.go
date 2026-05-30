package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"screen-translator/internal/ai"
	"screen-translator/internal/hardware"
	"screen-translator/internal/ocr"
	"screen-translator/internal/security"
	"time"
)

// App struct holds all application business logic
type App struct {
	ctx context.Context
}

// Startup is called when the application starts
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	if err := hardware.Init(); err != nil {
		fmt.Printf("[ERROR] Hardware detection failed: %v\n", err)
	}
}

// Shutdown is called when the application shuts down
func (a *App) Shutdown(ctx context.Context) {
	// Cleanup resources
}

// ============ HARDWARE DETECTION ============

// GetHardwareInfo returns system hardware specifications
func (a *App) GetHardwareInfo() map[string]interface{} {
	info, err := hardware.GetSystemInfo()
	if err != nil {
		return map[string]interface{}{"error": err.Error()}
	}
	return info
}

// GetRecommendedModel returns suggested AI model based on hardware
func (a *App) GetRecommendedModel() map[string]string {
	recommendation := hardware.RecommendModel()
	return recommendation
}

// GetHWID returns the unique hardware identifier for this device
func (a *App) GetHWID() string {
	hwid, err := security.GenerateHWID()
	if err != nil {
		return ""
	}
	return hwid
}

// ============ SCREEN CAPTURE & COORDINATES ============

// CaptureScreenRegion captures and crops a specific region of the screen
// Args: x1, y1, x2, y2 (top-left and bottom-right coordinates)
// Returns: temporary file path of captured image
func (a *App) CaptureScreenRegion(x1, y1, x2, y2 int) (string, error) {
	// TODO: Implement platform-specific screen capture
	// For now, return a placeholder
	tempFile := filepath.Join(os.TempDir(), fmt.Sprintf("screenshot_%d.png", time.Now().UnixNano()))
	return tempFile, nil
}

// ============ OCR PROCESSING ============

// ExtractTextFromImage performs OCR on an image file
func (a *App) ExtractTextFromImage(imagePath string) (string, error) {
	text, err := ocr.ExtractText(imagePath)
	if err != nil {
		return "", err
	}
	return text, nil
}

// ============ LOCAL AI TRANSLATION ============

// TranslateText translates text using local LLM
func (a *App) TranslateText(text string, sourceLanguage string, targetLanguage string) (string, error) {
	result, err := ai.TranslateWithContext(text, sourceLanguage, targetLanguage)
	if err != nil {
		return "", err
	}
	return result, nil
}

// GetOllamaModels returns list of available Ollama models
func (a *App) GetOllamaModels() ([]string, error) {
	models, err := ai.ListAvailableModels()
	if err != nil {
		return nil, err
	}
	return models, nil
}

// DownloadModel downloads a model from HuggingFace and loads into Ollama
func (a *App) DownloadModel(modelName string) (string, error) {
	// TODO: Implement model download and loading
	return fmt.Sprintf("Model %s download started", modelName), nil
}

// ============ LICENSING ============

// VerifyLicense checks if a license key is valid
func (a *App) VerifyLicense(licenseKey string) (bool, error) {
	isValid, err := security.VerifyOfflineLicense(licenseKey)
	if err != nil {
		return false, err
	}
	return isValid, nil
}

// GetLicenseStatus returns current license and quota status
func (a *App) GetLicenseStatus() map[string]interface{} {
	status, err := security.GetLicenseStatus()
	if err != nil {
		return map[string]interface{}{"error": err.Error()}
	}
	return status
}

// IncrementScanQuota increments daily scan count
func (a *App) IncrementScanQuota() error {
	return security.IncrementDailyQuota()
}

// ============ SYSTEM TRAY ============

// ShowMainWindow brings the main dashboard window to foreground
func (a *App) ShowMainWindow() {
	// TODO: Implement window visibility toggle
}

// HideToTray minimizes app to system tray
func (a *App) HideToTray() {
	// TODO: Implement system tray behavior
}

// Quit closes the application gracefully
func (a *App) Quit() {
	// TODO: Cleanup resources before exit
	os.Exit(0)
}

package ai

import (
	"fmt"
	"net/http"
	"time"
)

const (
	// Default Ollama server endpoint (runs locally)
	OllamaDefaultURL = "http://localhost:11434"
)

var (
	client *http.Client
)

func init() {
	client = &http.Client{
		Timeout: 30 * time.Second,
	}
}

// TranslateWithContext translates text using local Ollama LLM
func TranslateWithContext(text, sourceLanguage, targetLanguage string) (string, error) {
	// TODO: Implement context-aware translation
	// 1. Check image hash to avoid redundant calls
	// 2. Build semantic prompt for better translation
	// 3. Call Ollama API with selected model
	// 4. Cache results

	prompt := buildTranslationPrompt(text, sourceLanguage, targetLanguage)
	response, err := callOllamaAPI(prompt, "llama2") // Default model
	if err != nil {
		return "", err
	}

	return response, nil
}

// buildTranslationPrompt constructs a context-aware prompt
func buildTranslationPrompt(text, sourceLanguage, targetLanguage string) string {
	return fmt.Sprintf(`You are a professional translator. Your task is to translate the following text from %s to %s while preserving the original context and style.

Text to translate:
%s

Provide only the translated text without any explanations or notes.`, sourceLanguage, targetLanguage, text)
}

// callOllamaAPI makes a request to Ollama's generate endpoint
func callOllamaAPI(prompt, modelName string) (string, error) {
	// TODO: Replace with actual Ollama API call
	// Expected endpoint: POST http://localhost:11434/api/generate
	// Request body:
	// {
	//   "model": "llama2",
	//   "prompt": "...",
	//   "stream": false
	// }

	return fmt.Sprintf("[Translated with %s]: %s", modelName, prompt), nil
}

// ListAvailableModels returns list of models available in Ollama
func ListAvailableModels() ([]string, error) {
	// TODO: Call Ollama API to list available models
	// GET http://localhost:11434/api/tags

	return []string{
		"Gemma-2B-Instruct-Q4_K_M",
		"Qwen2.5-1.5B-Instruct",
		"Phi-3-mini-4K-Instruct",
		"Gemma-7B-Q4",
		"Llama-3-8B-Instruct-Q4_K_M",
	}, nil
}

// DownloadModel pulls a model from HuggingFace and loads into Ollama
func DownloadModel(modelName string) (chan string, error) {
	// TODO: Implement model download and streaming progress
	// 1. Download .gguf file from HuggingFace
	// 2. Create Ollama model config
	// 3. Stream progress updates back to frontend

	progressChan := make(chan string, 100)
	go func() {
		progressChan <- fmt.Sprintf("Starting download of %s...", modelName)
		progressChan <- "Download progress: 25%"
		progressChan <- "Download progress: 50%"
		progressChan <- "Download progress: 75%"
		progressChan <- fmt.Sprintf("Successfully loaded %s", modelName)
		close(progressChan)
	}()

	return progressChan, nil
}

// OllamaHealthCheck verifies Ollama is running and accessible
func OllamaHealthCheck() (bool, error) {
	// TODO: Ping Ollama endpoint to check if it's alive
	url := OllamaDefaultURL + "/api/tags"
	resp, err := client.Get(url)
	if err != nil {
		return false, fmt.Errorf("Ollama not accessible: %v", err)
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK, nil
}

// ImageHashCache stores recently processed images to avoid redundant LLM calls
type ImageHashCache struct {
	Hash   string
	Text   string
	Result string
	Time   time.Time
}

var cache []ImageHashCache

// GetCachedTranslation returns cached translation if available (within 5 seconds)
func GetCachedTranslation(imageHash string) (string, bool) {
	for i := range cache {
		if cache[i].Hash == imageHash && time.Since(cache[i].Time) < 5*time.Second {
			return cache[i].Result, true
		}
	}
	return "", false
}

// SetCachedTranslation stores translation result in cache
func SetCachedTranslation(imageHash, text, result string) {
	cache = append(cache, ImageHashCache{
		Hash:   imageHash,
		Text:   text,
		Result: result,
		Time:   time.Now(),
	})

	// Keep cache size limited
	if len(cache) > 100 {
		cache = cache[1:]
	}
}

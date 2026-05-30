package hardware

import (
	"fmt"
	"runtime"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
)

var hardwareInfo map[string]interface{}

// Init initializes hardware detection module
func Init() error {
	hardwareInfo = make(map[string]interface{})
	return nil
}

// GetSystemInfo returns comprehensive hardware information
func GetSystemInfo() (map[string]interface{}, error) {
	info := make(map[string]interface{})

	// CPU Information
	cpuInfo, err := cpu.Info()
	if err == nil && len(cpuInfo) > 0 {
		info["cpu_model"] = cpuInfo[0].ModelName
		info["cpu_cores"] = runtime.NumCPU()
	}

	// Memory Information
	vmInfo, err := mem.VirtualMemory()
	if err == nil {
		info["ram_total_gb"] = float64(vmInfo.Total) / (1024 * 1024 * 1024)
		info["ram_available_gb"] = float64(vmInfo.Available) / (1024 * 1024 * 1024)
	}

	// System Information
	hostInfo, err := host.Info()
	if err == nil {
		info["os"] = hostInfo.OS
		info["platform"] = hostInfo.Platform
		info["hostname"] = hostInfo.Hostname
	}

	// GPU Detection (placeholder)
	info["gpu_detected"] = detectGPU()

	return info, nil
}

// RecommendModel returns suggested AI model based on hardware specs
func RecommendModel() map[string]string {
	recommendation := make(map[string]string)

	// Get current memory stats
	vmInfo, err := mem.VirtualMemory()
	if err != nil {
		recommendation["error"] = "Cannot detect VRAM"
		return recommendation
	}

	vramGB := float64(vmInfo.Total) / (1024 * 1024 * 1024)

	// Decision logic based on VRAM
	if vramGB < 2 {
		recommendation["model"] = "Gemma-2B-Instruct-Q4_K_M"
		recommendation["context_window"] = "256"
		recommendation["device"] = "CPU/NPU"
		recommendation["tier"] = "LOW_END"
		recommendation["note"] = "Optimized for low-resource systems"

	} else if vramGB >= 2 && vramGB < 4 {
		recommendation["model"] = "Qwen2.5-1.5B-Instruct"
		recommendation["context_window"] = "512"
		recommendation["device"] = "CPU"
		recommendation["tier"] = "LOW_MID"
		recommendation["note"] = "Balanced performance for older hardware"

	} else if vramGB >= 4 && vramGB < 6 {
		recommendation["model"] = "Phi-3-mini-4K-Instruct"
		recommendation["context_window"] = "4096"
		recommendation["device"] = "GPU"
		recommendation["tier"] = "MID_RANGE"
		recommendation["note"] = "Good balance of quality and speed"

	} else if vramGB >= 6 && vramGB < 12 {
		recommendation["model"] = "Gemma-7B-Q4"
		recommendation["context_window"] = "8192"
		recommendation["device"] = "GPU"
		recommendation["tier"] = "HIGH"
		recommendation["note"] = "Excellent translation quality"

	} else {
		recommendation["model"] = "Llama-3-8B-Instruct-Q4_K_M"
		recommendation["context_window"] = "8192"
		recommendation["device"] = "GPU"
		recommendation["tier"] = "ULTRA_HIGH"
		recommendation["note"] = "Premium model for high-end systems"
	}

	recommendation["detected_vram_gb"] = fmt.Sprintf("%.2f", vramGB)

	return recommendation
}

// detectGPU checks if GPU is available (placeholder)
func detectGPU() string {
	// TODO: Implement GPU detection for Windows/macOS
	// - Windows: NVIDIA CUDA, AMD ROCm detection
	// - macOS: Metal GPU detection
	return "Not implemented yet"
}

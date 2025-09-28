package debug

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// GSILogger captures GSI ticks for analysis
type GSILogger struct {
	outputDir   string
	tickCount   int
	maxTicks    int
	enabled     bool
}

// NewGSILogger creates a new GSI logger
func NewGSILogger(outputDir string, maxTicks int) *GSILogger {
	// Create output directory
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		fmt.Printf("Failed to create GSI debug directory: %v\n", err)
		return &GSILogger{enabled: false}
	}

	return &GSILogger{
		outputDir: outputDir,
		maxTicks:  maxTicks,
		enabled:   true,
	}
}

// OnGameStateChange implements gsi.Observer interface
func (gl *GSILogger) OnGameStateChange(gameState string) {
	// This observer doesn't need to react to game state changes
	// It's handled in LogTick method
}

// LogTick saves a GSI tick to file for analysis
func (gl *GSILogger) LogTick(jsonData string) {
	if !gl.enabled || gl.tickCount >= gl.maxTicks {
		return
	}

	gl.tickCount++
	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("gsi_tick_%03d_%s.json", gl.tickCount, timestamp)
	filepath := filepath.Join(gl.outputDir, filename)

	if err := os.WriteFile(filepath, []byte(jsonData), 0644); err != nil {
		fmt.Printf("Failed to save GSI tick: %v\n", err)
		return
	}

	fmt.Printf("📝 GSI Tick %d/%d saved: %s\n", gl.tickCount, gl.maxTicks, filename)

	if gl.tickCount >= gl.maxTicks {
		fmt.Printf("🎯 GSI Logger: Captured %d ticks! Check %s folder\n", gl.maxTicks, gl.outputDir)
		gl.enabled = false
	}
}

// IsEnabled returns if logger is still capturing
func (gl *GSILogger) IsEnabled() bool {
	return gl.enabled && gl.tickCount < gl.maxTicks
}

package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds all application configuration
type Config struct {
	// Server configuration
	Port int

	// Voice configuration
	ElevenLabsAPIKey  string
	ElevenLabsVoiceID string
	VoiceCachePath    string

	// Paths
	ConfigPath string
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	// Try to load .env file from internal/config (optional)
	_ = godotenv.Load("internal/config/.env")

	cfg := &Config{
		Port:              getEnvAsInt("SERVER_PORT", 3001),
		ElevenLabsAPIKey:  os.Getenv("ELEVENLABS_API_KEY"),
		ElevenLabsVoiceID: os.Getenv("ELEVENLABS_VOICE_ID"),
		VoiceCachePath:    getEnv("VOICE_CACHE_PATH", "./voice-cache"),
		ConfigPath:        "internal/config/.env",
	}

	return cfg, nil
}

// Validate checks if required configuration is present
func (c *Config) Validate() error {
	// Voice is optional, but if API key is provided, voice ID should also be provided
	if c.ElevenLabsAPIKey != "" && c.ElevenLabsVoiceID == "" {
		return ErrMissingVoiceID
	}

	return nil
}

// HasVoiceConfig returns true if voice configuration is complete
func (c *Config) HasVoiceConfig() bool {
	return c.ElevenLabsAPIKey != "" && c.ElevenLabsVoiceID != ""
}

// getEnv gets environment variable with default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsInt gets environment variable as integer with default value
func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

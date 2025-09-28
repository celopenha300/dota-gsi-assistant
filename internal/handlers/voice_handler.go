package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gopxl/beep"
	"github.com/gopxl/beep/mp3"
	"github.com/gopxl/beep/speaker"
	"github.com/gopxl/beep/wav"
	"github.com/sirupsen/logrus"
)

// VoiceHandler handles voice announcements using ElevenLabs + beep
type VoiceHandler struct {
	apiKey      string
	voiceID     string
	cachePath   string
	logger      *logrus.Entry
	enabled     bool
	initialized bool
}

// NewVoiceHandler creates a new voice handler
func NewVoiceHandler(apiKey, voiceID, cachePath string, logger *logrus.Entry) (*VoiceHandler, error) {
	// Validate configuration
	if apiKey != "" && voiceID == "" {
		return nil, fmt.Errorf("ELEVENLABS_VOICE_ID is required when ELEVENLABS_API_KEY is provided")
	}

	// Create cache directory
	if err := os.MkdirAll(cachePath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create voice cache directory: %w", err)
	}

	enabled := apiKey != ""
	
	vh := &VoiceHandler{
		apiKey:    apiKey,
		voiceID:   voiceID,
		cachePath: cachePath,
		logger:    logger,
		enabled:   enabled,
	}

	// Log configuration status
	if enabled {
		logger.Info("🎵 Voice handler initialized with ElevenLabs")
	} else {
		logger.Warn("🔇 Voice handler disabled - no API key provided")
	}

	return vh, nil
}

// Handle processes voice events
func (vh *VoiceHandler) Handle(eventType string, data interface{}) {
	if !vh.enabled {
		return
	}

	// Initialize speaker if needed
	if !vh.initialized {
		vh.initSpeaker()
	}

	message := vh.getMessageForEvent(eventType, data)
	if message != "" {
		vh.speak(message)
	}
}

// initSpeaker initializes the audio speaker
func (vh *VoiceHandler) initSpeaker() {
	// Initialize with common sample rate
	sampleRate := beep.SampleRate(22050)
	if err := speaker.Init(sampleRate, sampleRate.N(time.Second/10)); err != nil {
		vh.logger.WithError(err).Error("Failed to initialize speaker")
		vh.enabled = false
		return
	}
	vh.initialized = true
	vh.logger.Info("🔊 Voice speaker initialized")
}

// speak generates and plays voice audio
func (vh *VoiceHandler) speak(text string) {
	go func() {
		// Check cache first
		cacheFile := vh.getCacheFilePath(text)
		if _, err := os.Stat(cacheFile); err == nil {
			vh.playAudioFile(cacheFile)
			return
		}

		// Generate with ElevenLabs
		audioData, err := vh.generateVoice(text)
		if err != nil {
			vh.logger.WithError(err).Error("Failed to generate voice")
			return
		}

		// Save to cache
		if err := os.WriteFile(cacheFile, audioData, 0644); err != nil {
			vh.logger.WithError(err).Error("Failed to cache audio")
		}

		// Play audio
		vh.playAudioFile(cacheFile)
	}()
}

// generateVoice calls ElevenLabs API
func (vh *VoiceHandler) generateVoice(text string) ([]byte, error) {
	url := fmt.Sprintf("https://api.elevenlabs.io/v1/text-to-speech/%s", vh.voiceID)
	
	payload := map[string]interface{}{
		"text": text,
		"model_id": "eleven_multilingual_v2",
		"voice_settings": map[string]interface{}{
			"stability":        0.5,
			"similarity_boost": 0.75,
		},
	}

	jsonData, _ := json.Marshal(payload)
	
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "audio/mpeg")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("xi-api-key", vh.apiKey)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ElevenLabs API error: %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}

// playAudioFile plays audio using beep
func (vh *VoiceHandler) playAudioFile(filePath string) {
	file, err := os.Open(filePath)
	if err != nil {
		vh.logger.WithError(err).Error("Failed to open audio file")
		return
	}
	defer file.Close()

	var streamer beep.StreamSeekCloser
	var format beep.Format

	// Detect format and decode
	ext := filepath.Ext(filePath)
	switch ext {
	case ".mp3":
		streamer, format, err = mp3.Decode(file)
	case ".wav":
		streamer, format, err = wav.Decode(file)
	default:
		// Try MP3 first (ElevenLabs default)
		streamer, format, err = mp3.Decode(file)
	}

	if err != nil {
		vh.logger.WithError(err).Error("Failed to decode audio")
		return
	}
	defer streamer.Close()

	// Resample if needed
	resampled := beep.Resample(4, format.SampleRate, 22050, streamer)
	
	// Play audio
	done := make(chan bool)
	speaker.Play(beep.Seq(resampled, beep.Callback(func() {
		done <- true
	})))

	<-done
}

// getCacheFilePath generates cache file path for text
func (vh *VoiceHandler) getCacheFilePath(text string) string {
	// Simple hash-based filename
	filename := fmt.Sprintf("voice_%x.mp3", []byte(text))
	return filepath.Join(vh.cachePath, filename)
}

// getMessageForEvent returns Portuguese message for event
func (vh *VoiceHandler) getMessageForEvent(eventType string, data interface{}) string {
	switch eventType {
	case EventGameStateChange:
		if payload, ok := data.(map[string]interface{}); ok {
			if to, exists := payload["to"]; exists {
				return vh.getGameStateMessage(to.(string))
			}
		}
	case EventHeroHealthLow:
		return "Vida baixa!"
	case EventHeroManaLow:
		return "Mana baixa!"
	case EventHeroDeath:
		if payload, ok := data.(map[string]interface{}); ok {
			if deathsDiff, exists := payload["deaths_diff"]; exists {
				if diff := deathsDiff.(int64); diff > 1 {
					return "Você morreu várias vezes!"
				}
			}
		}
		return "Você morreu!"
	case EventHeroLevelUp:
		if payload, ok := data.(map[string]interface{}); ok {
			if level, exists := payload["level"]; exists {
				return fmt.Sprintf("Level %d alcançado!", level)
			}
		}
		return "Level up!"
	case EventUltimateReady:
		return "Ultimate pronto!"
	case EventTPReady:
		return "TP disponível!"
	}
	return ""
}

// getGameStateMessage returns Portuguese message for game state
func (vh *VoiceHandler) getGameStateMessage(gameState string) string {
	switch gameState {
	case "DOTA_GAMERULES_STATE_HERO_SELECTION":
		return "Seleção de heróis iniciada"
	case "DOTA_GAMERULES_STATE_STRATEGY_TIME":
		return "Tempo de estratégia"
	case "DOTA_GAMERULES_STATE_PRE_GAME":
		return "Pré-jogo iniciado"
	case "DOTA_GAMERULES_STATE_GAME_IN_PROGRESS":
		return "Partida em andamento"
	case "DOTA_GAMERULES_STATE_POST_GAME":
		return "Partida finalizada"
	default:
		return ""
	}
}

// SetEnabled enables/disables voice
func (vh *VoiceHandler) SetEnabled(enabled bool) {
	vh.enabled = enabled && vh.apiKey != ""
	vh.logger.WithField("enabled", vh.enabled).Info("Voice handler state changed")
}

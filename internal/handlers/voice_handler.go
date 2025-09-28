package handlers

import (
	"bytes"
	"dota-gsi-server/internal/config"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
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

	// Get cache path from dynamic config or fallback to static
	finalCachePath := cachePath
	if config.Dynamic != nil {
		if dynamicPath := config.Dynamic.GetString("audio.cache_path"); dynamicPath != "" {
			finalCachePath = dynamicPath
			logger.WithField("cache_path", finalCachePath).Info("Using dynamic config for voice cache path")
		}
	}

	// Create cache directory
	if err := os.MkdirAll(finalCachePath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create voice cache directory: %w", err)
	}

	enabled := apiKey != ""

	vh := &VoiceHandler{
		apiKey:    apiKey,
		voiceID:   voiceID,
		cachePath: finalCachePath,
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
		vh.speakWithData(message, eventType, data)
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

// speak generates and plays voice audio with semantic caching
func (vh *VoiceHandler) speakWithData(text string, eventType string, data interface{}) {
	go func() {
		// Try semantic cache path first
		cacheFile := vh.getCacheFilePathSemantic(eventType, data)

		// Check if semantic cache file exists
		if _, err := os.Stat(cacheFile); err == nil {
			vh.logger.WithField("cache_file", filepath.Base(cacheFile)).Debug("Using semantic cache")
			vh.playAudioFile(cacheFile)
			return
		}

		// Fallback to hash-based cache
		hashCacheFile := vh.getCacheFilePath(text)
		if _, err := os.Stat(hashCacheFile); err == nil {
			vh.logger.WithField("cache_file", filepath.Base(hashCacheFile)).Debug("Using hash cache")
			vh.playAudioFile(hashCacheFile)
			return
		}

		// Generate with ElevenLabs
		audioData, err := vh.generateVoice(text)
		if err != nil {
			vh.logger.WithError(err).Error("Failed to generate voice")
			return
		}

		// Save to semantic cache path
		if err := os.WriteFile(cacheFile, audioData, 0644); err != nil {
			vh.logger.WithError(err).Error("Failed to cache audio")
			// Try hash-based cache as fallback
			if err := os.WriteFile(hashCacheFile, audioData, 0644); err != nil {
				vh.logger.WithError(err).Error("Failed to cache audio (fallback)")
			}
		}

		// Play audio
		vh.playAudioFile(cacheFile)
	}()
}

// speak generates and plays voice audio (legacy method for compatibility)
func (vh *VoiceHandler) speak(text string) {
	vh.speakWithData(text, "", nil)
}

// generateVoice calls ElevenLabs API
func (vh *VoiceHandler) generateVoice(text string) ([]byte, error) {
	url := fmt.Sprintf("https://api.elevenlabs.io/v1/text-to-speech/%s", vh.voiceID)

	payload := map[string]interface{}{
		"text":     text,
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

// getCacheFilePath generates cache file path based on text hash
func (vh *VoiceHandler) getCacheFilePath(text string) string {
	// Check dynamic config for cache path updates
	cachePath := vh.cachePath
	if config.Dynamic != nil {
		if dynamicPath := config.Dynamic.GetString("audio.cache_path"); dynamicPath != "" {
			cachePath = dynamicPath
		}
	}
	// Create filename based on text content for parameter-aware caching
	// This ensures different parameters generate different cache files
	// e.g., "Runa em 30 segundos" -> different file than "Runa em 20 segundos"
	hash := fmt.Sprintf("%x", []byte(text))

	// Limit hash length for filesystem compatibility
	if len(hash) > 16 {
		hash = hash[:16]
	}

	filename := fmt.Sprintf("voice_%s.mp3", hash)
	return filepath.Join(cachePath, filename)
}

// getCacheFilePathSemantic generates semantic cache file path based on event type and parameters
func (vh *VoiceHandler) getCacheFilePathSemantic(eventType string, data interface{}) string {
	// Check dynamic config for cache path updates
	cachePath := vh.cachePath
	if config.Dynamic != nil {
		if dynamicPath := config.Dynamic.GetString("audio.cache_path"); dynamicPath != "" {
			cachePath = dynamicPath
		}
	}

	// Convert data to map for easier access
	dataMap := make(map[string]interface{})
	if m, ok := data.(map[string]interface{}); ok {
		dataMap = m
	}

	var filename string

	// Generate semantic filenames based on event type and parameters
	switch eventType {
	// Rune warnings with timing
	case "bounty_rune_warning", "power_rune_warning", "wisdom_rune_warning":
		if seconds, exists := dataMap["warning_seconds"]; exists {
			filename = fmt.Sprintf("%s_%ds.mp3", eventType, seconds)
		} else {
			filename = fmt.Sprintf("%s.mp3", eventType)
		}

	// Hero events with values
	case "hero_health_low", "hero_health_critical":
		if health, exists := dataMap["health"]; exists {
			filename = fmt.Sprintf("%s_%dpct.mp3", eventType, health)
		} else if value, exists := dataMap["value"]; exists {
			filename = fmt.Sprintf("%s_%dpct.mp3", eventType, value)
		} else {
			filename = fmt.Sprintf("%s.mp3", eventType)
		}

	case "hero_mana_low":
		if mana, exists := dataMap["mana"]; exists {
			filename = fmt.Sprintf("%s_%dpct.mp3", eventType, mana)
		} else if value, exists := dataMap["value"]; exists {
			filename = fmt.Sprintf("%s_%dpct.mp3", eventType, value)
		} else {
			filename = fmt.Sprintf("%s.mp3", eventType)
		}

	case "hero_level_up", "hero_ultimate_ready":
		if level, exists := dataMap["level"]; exists {
			filename = fmt.Sprintf("%s_lv%d.mp3", eventType, level)
		} else {
			filename = fmt.Sprintf("%s.mp3", eventType)
		}

	case "hero_death":
		if deathsDiff, exists := dataMap["deaths_diff"]; exists {
			filename = fmt.Sprintf("%s_%dx.mp3", eventType, deathsDiff)
		} else {
			filename = fmt.Sprintf("%s.mp3", eventType)
		}

	// Timing events
	case "catapult_warning", "creep_wave_warning":
		if seconds, exists := dataMap["warning_seconds"]; exists {
			filename = fmt.Sprintf("%s_%ds.mp3", eventType, seconds)
		} else {
			filename = fmt.Sprintf("%s.mp3", eventType)
		}

	case "day_night_warning":
		if subkey, exists := dataMap["subkey"]; exists {
			if seconds, exists := dataMap["warning_seconds"]; exists {
				filename = fmt.Sprintf("%s_%s_%ds.mp3", eventType, subkey, seconds)
			} else {
				filename = fmt.Sprintf("%s_%s.mp3", eventType, subkey)
			}
		} else {
			filename = fmt.Sprintf("%s.mp3", eventType)
		}

	case "day_night_change":
		if isDaytime, exists := dataMap["daytime"]; exists {
			if isDaytime.(bool) {
				filename = "day_night_change_day.mp3"
			} else {
				filename = "day_night_change_night.mp3"
			}
		} else {
			filename = fmt.Sprintf("%s.mp3", eventType)
		}

	case "game_state_change":
		if to, exists := dataMap["to"]; exists {
			state := strings.ToLower(strings.ReplaceAll(to.(string), "_", ""))
			filename = fmt.Sprintf("%s_%s.mp3", eventType, state)
		} else {
			filename = fmt.Sprintf("%s.mp3", eventType)
		}

	case "score_change":
		if radiantScore, rExists := dataMap["radiant_score"]; rExists {
			if direScore, dExists := dataMap["dire_score"]; dExists {
				if radiantDiff, exists := dataMap["radiant_diff"]; exists {
					if radiantDiff.(int64) > 0 {
						filename = fmt.Sprintf("score_radiant_%dv%d.mp3", radiantScore, direScore)
					} else {
						filename = fmt.Sprintf("score_dire_%dv%d.mp3", direScore, radiantScore)
					}
				} else {
					filename = fmt.Sprintf("score_%dv%d.mp3", radiantScore, direScore)
				}
			} else {
				filename = fmt.Sprintf("%s.mp3", eventType)
			}
		} else {
			filename = fmt.Sprintf("%s.mp3", eventType)
		}

	// Milestone events
	case "game_milestone_10min", "game_milestone_20min", "game_milestone_30min":
		filename = fmt.Sprintf("%s.mp3", eventType)

	case "stack_timing":
		if minute, exists := dataMap["minute"]; exists {
			filename = fmt.Sprintf("%s_min%d.mp3", eventType, minute)
		} else {
			filename = fmt.Sprintf("%s.mp3", eventType)
		}

	default:
		// Fallback to simple event type naming
		filename = fmt.Sprintf("%s.mp3", strings.ReplaceAll(eventType, " ", "_"))
	}

	// Sanitize filename
	filename = strings.ToLower(filename)
	filename = strings.ReplaceAll(filename, " ", "_")

	return filepath.Join(cachePath, filename)
}


// getMessageForEvent returns message using dynamic config templates
func (vh *VoiceHandler) getMessageForEvent(eventType string, data interface{}) string {
	// Use dynamic config if available
	if config.Dynamic != nil {
		// Convert data to map if needed
		dataMap := make(map[string]interface{})
		if m, ok := data.(map[string]interface{}); ok {
			dataMap = m
		}

		// Special handling for game state changes
		if eventType == "game_state_change" {
			if to, exists := dataMap["to"]; exists {
				dataMap["subkey"] = to.(string)
				return config.Dynamic.GetMessage("game_state_change", dataMap)
			}
		}

		// Special handling for day/night changes
		if eventType == "day_night_change" {
			if isDaytime, exists := dataMap["daytime"]; exists {
				if isDaytime.(bool) {
					dataMap["subkey"] = "day"
				} else {
					dataMap["subkey"] = "night"
				}
				return config.Dynamic.GetMessage("day_night_change", dataMap)
			}
		}

		// Special handling for day/night warnings
		if eventType == "day_night_warning" {
			if subkey, exists := dataMap["subkey"]; exists {
				return config.Dynamic.GetMessage("day_night_warning."+subkey.(string), dataMap)
			}
		}

		// Special handling for score changes
		if eventType == "score_change" {
			if radiantDiff, exists := dataMap["radiant_diff"]; exists {
				if radiantDiff.(int64) > 0 {
					dataMap["subkey"] = "radiant"
				} else {
					dataMap["subkey"] = "dire"
				}
				return config.Dynamic.GetMessage("score_change", dataMap)
			}
		}

		// Special handling for death (singular vs plural)
		if eventType == "hero_death" {
			if deathsDiff, exists := dataMap["deaths_diff"]; exists {
				if diff := deathsDiff.(int64); diff > 1 {
					return config.Dynamic.GetMessage("hero_death_multiple", dataMap)
				}
			}
			return config.Dynamic.GetMessage("hero_death", dataMap)
		}

		// Get message from config
		message := config.Dynamic.GetMessage(eventType, dataMap)
		if message != "" && message != eventType {
			return message
		}
	}

	// Fallback to hardcoded messages
	return vh.getStaticMessage(eventType, data)
}

// getStaticMessage returns hardcoded fallback messages
func (vh *VoiceHandler) getStaticMessage(eventType string, data interface{}) string {
	switch eventType {
	case "hero_health_low":
		return "Vida baixa!"
	case "hero_mana_low":
		return "Mana baixa!"
	case "hero_death":
		return "Você morreu!"
	case "hero_level_up":
		return "Level up!"
	case "hero_ultimate_ready":
		return "Ultimate pronto!"
	case "bounty_rune_warning":
		return "Runa de recompensa em breve!"
	case "power_rune_warning":
		return "Runa de poder em breve!"
	case "wisdom_rune_warning":
		return "Runa de sabedoria em breve!"
	case "catapult_warning":
		return "Catapulta chegando!"
	case "stack_timing":
		return "Hora de stackar!"
	case "game_milestone_10min":
		return "10 minutos de jogo!"
	case "game_milestone_20min":
		return "20 minutos de jogo!"
	case "game_milestone_30min":
		return "30 minutos de jogo!"
	default:
		return ""
	}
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

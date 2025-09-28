package consumers

import (
	"dota-gsi-server/internal/config"
	"dota-gsi-server/internal/events"
	"dota-gsi-server/internal/handlers"
	"fmt"

	"github.com/sirupsen/logrus"
	"github.com/tidwall/gjson"
)

// RuneConsumer monitors game time and alerts before rune spawns
type RuneConsumer struct {
	logger           *logrus.Entry
	lastGameTime     int64
	eventChan        <-chan events.TickEvent
	stopChan         chan struct{}
	handlers         []handlers.Handler
	lastAlertedRunes map[string]int64 // Track last alerted time for each rune type
}

// NewRuneConsumer creates a new rune consumer
func NewRuneConsumer(eventBus *events.EventBus, logger *logrus.Entry, handlerList []handlers.Handler) *RuneConsumer {
	return &RuneConsumer{
		logger:           logger,
		eventChan:        eventBus.Subscribe(),
		stopChan:         make(chan struct{}),
		handlers:         handlerList,
		lastAlertedRunes: make(map[string]int64),
	}
}

// Start begins consuming events
func (rc *RuneConsumer) Start() {
	go rc.consume()
	rc.logger.Info("💎 RuneConsumer started")
}

// Stop stops the consumer
func (rc *RuneConsumer) Stop() {
	close(rc.stopChan)
	rc.logger.Info("💎 RuneConsumer stopped")
}

// consume processes TickEvents
func (rc *RuneConsumer) consume() {
	for {
		select {
		case event := <-rc.eventChan:
			rc.processRuneTimings(event)
		case <-rc.stopChan:
			return
		}
	}
}

// processRuneTimings checks game time and alerts for upcoming runes
func (rc *RuneConsumer) processRuneTimings(event events.TickEvent) {
	jsonData := gjson.ParseBytes(event.RawJSON)
	gameTime := jsonData.Get("map.game_time").Int()

	// Only process if game is in progress
	gameState := jsonData.Get("map.game_state").String()
	if gameState != "DOTA_GAMERULES_STATE_GAME_IN_PROGRESS" {
		return
	}

	// Skip if no time change
	if gameTime == rc.lastGameTime {
		return
	}

	// Get warning seconds from config for each rune type
	bountyWarning := rc.getWarningSeconds("bounty_rune_warning")
	powerWarning := rc.getWarningSeconds("power_rune_warning")
	wisdomWarning := rc.getWarningSeconds("wisdom_rune_warning")

	// Check bounty runes (every 3 minutes starting at 0:00)
	rc.checkBountyRunes(gameTime, bountyWarning)

	// Check power runes (every 2 minutes starting at 6:00)
	rc.checkPowerRunes(gameTime, powerWarning)

	// Check wisdom runes (every 7 minutes starting at 7:00)
	rc.checkWisdomRunes(gameTime, wisdomWarning)

	rc.lastGameTime = gameTime
}

// checkBountyRunes checks for bounty rune spawns
func (rc *RuneConsumer) checkBountyRunes(gameTime, warningSeconds int64) {
	if !rc.isEventEnabled("bounty_rune_warning") {
		return
	}

	// Bounty runes spawn at 0:00 and every 3 minutes
	interval := int64(180) // Get from config if available
	if config.Dynamic != nil {
		if cfg := config.Dynamic.Get("timings.bounty_rune_warning.interval"); cfg != nil {
			interval = int64(config.Dynamic.GetInt("timings.bounty_rune_warning.interval"))
		}
	}

	nextSpawn := ((gameTime / interval) + 1) * interval

	// If we're within warning time and haven't alerted yet
	if gameTime >= nextSpawn-warningSeconds && rc.lastAlertedRunes["bounty"] != nextSpawn {
		rc.handleEvent("bounty_rune_warning", map[string]interface{}{
			"warning_seconds": nextSpawn - gameTime,
			"spawn_time":      nextSpawn,
			"current_time":    gameTime,
		})
		rc.lastAlertedRunes["bounty"] = nextSpawn
	}
}

// checkPowerRunes checks for power rune spawns
func (rc *RuneConsumer) checkPowerRunes(gameTime, warningSeconds int64) {
	if !rc.isEventEnabled("power_rune_warning") {
		return
	}

	firstSpawn := int64(360)
	interval := int64(120)

	// Get from config if available
	if config.Dynamic != nil {
		if cfg := config.Dynamic.Get("timings.power_rune_warning.first_spawn"); cfg != nil {
			firstSpawn = int64(config.Dynamic.GetInt("timings.power_rune_warning.first_spawn"))
		}
		if cfg := config.Dynamic.Get("timings.power_rune_warning.interval"); cfg != nil {
			interval = int64(config.Dynamic.GetInt("timings.power_rune_warning.interval"))
		}
	}

	// Power runes spawn every 2 minutes starting at 6:00
	if gameTime < firstSpawn {
		return
	}

	// Calculate next spawn
	timeSinceStart := gameTime - firstSpawn
	nextSpawn := firstSpawn + ((timeSinceStart/interval)+1)*interval

	// If we're within warning time and haven't alerted yet
	if gameTime >= nextSpawn-warningSeconds && rc.lastAlertedRunes["power"] != nextSpawn {
		rc.handleEvent("power_rune_warning", map[string]interface{}{
			"warning_seconds": nextSpawn - gameTime,
			"spawn_time":      nextSpawn,
			"current_time":    gameTime,
		})
		rc.lastAlertedRunes["power"] = nextSpawn
	}
}

// checkWisdomRunes checks for wisdom rune spawns
func (rc *RuneConsumer) checkWisdomRunes(gameTime, warningSeconds int64) {
	if !rc.isEventEnabled("wisdom_rune_warning") {
		return
	}

	firstSpawn := int64(420)
	interval := int64(420)

	// Get from config if available
	if config.Dynamic != nil {
		if cfg := config.Dynamic.Get("timings.wisdom_rune_warning.first_spawn"); cfg != nil {
			firstSpawn = int64(config.Dynamic.GetInt("timings.wisdom_rune_warning.first_spawn"))
		}
		if cfg := config.Dynamic.Get("timings.wisdom_rune_warning.interval"); cfg != nil {
			interval = int64(config.Dynamic.GetInt("timings.wisdom_rune_warning.interval"))
		}
	}

	// Wisdom runes spawn every 7 minutes starting at 7:00
	if gameTime < firstSpawn {
		return
	}

	// Calculate next spawn
	timeSinceStart := gameTime - firstSpawn
	nextSpawn := firstSpawn + ((timeSinceStart/interval)+1)*interval

	// If we're within warning time and haven't alerted yet
	if gameTime >= nextSpawn-warningSeconds && rc.lastAlertedRunes["wisdom"] != nextSpawn {
		rc.handleEvent("wisdom_rune_warning", map[string]interface{}{
			"warning_seconds": nextSpawn - gameTime,
			"spawn_time":      nextSpawn,
			"current_time":    gameTime,
		})
		rc.lastAlertedRunes["wisdom"] = nextSpawn
	}
}

// Helper methods

// getWarningSeconds gets the warning seconds for a specific rune type
func (rc *RuneConsumer) getWarningSeconds(runeType string) int64 {
	defaultWarning := int64(30)
	if config.Dynamic == nil {
		return defaultWarning
	}

	path := fmt.Sprintf("timings.%s.warning_seconds", runeType)
	if val := config.Dynamic.GetInt(path); val > 0 {
		return int64(val)
	}
	return defaultWarning
}

// isEventEnabled checks if a rune warning is enabled
func (rc *RuneConsumer) isEventEnabled(eventType string) bool {
	if config.Dynamic == nil {
		return true // Default to enabled
	}

	path := fmt.Sprintf("timings.%s.enabled", eventType)
	return config.Dynamic.GetBool(path)
}

// handleEvent sends event to all handlers
func (rc *RuneConsumer) handleEvent(eventType string, data interface{}) {
	rc.logger.WithFields(logrus.Fields{
		"event_type": eventType,
		"data":       data,
	}).Debug("💎 Rune event detected")

	// Send to all handlers
	for _, handler := range rc.handlers {
		handler.Handle(eventType, data)
	}
}

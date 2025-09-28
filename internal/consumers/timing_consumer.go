package consumers

import (
	"dota-gsi-server/internal/config"
	"dota-gsi-server/internal/events"
	"dota-gsi-server/internal/handlers"
	"fmt"

	"github.com/sirupsen/logrus"
	"github.com/tidwall/gjson"
)

// TimingConsumer handles all timing-based alerts (catapults, creeps, stack, milestones)
type TimingConsumer struct {
	logger            *logrus.Entry
	eventChan         <-chan events.TickEvent
	stopChan          chan struct{}
	handlers          []handlers.Handler
	lastAlertTime     map[string]int64 // Track last alert game time for each event type
	lastGameTime      int64
	gameInProgress    bool
	isDaytime         bool
	lastDayNightAlert int64
}

// NewTimingConsumer creates a new timing consumer
func NewTimingConsumer(eventBus *events.EventBus, logger *logrus.Entry, handlerList []handlers.Handler) *TimingConsumer {
	return &TimingConsumer{
		logger:        logger,
		eventChan:     eventBus.Subscribe(),
		stopChan:      make(chan struct{}),
		handlers:      handlerList,
		lastAlertTime: make(map[string]int64),
	}
}

// Start begins consuming events
func (tc *TimingConsumer) Start() {
	go tc.consume()
	tc.logger.Info("⏰ TimingConsumer started")
}

// Stop stops the consumer
func (tc *TimingConsumer) Stop() {
	close(tc.stopChan)
	tc.logger.Info("⏰ TimingConsumer stopped")
}

// consume processes TickEvents
func (tc *TimingConsumer) consume() {
	for {
		select {
		case event := <-tc.eventChan:
			tc.processTimingEvents(event)
		case <-tc.stopChan:
			return
		}
	}
}

// processTimingEvents checks for all timing-based events
func (tc *TimingConsumer) processTimingEvents(event events.TickEvent) {
	jsonData := gjson.ParseBytes(event.RawJSON)
	gameTime := jsonData.Get("map.game_time").Int()
	gameState := jsonData.Get("map.game_state").String()
	daytime := jsonData.Get("map.daytime").Bool()

	// Only process if game is in progress
	tc.gameInProgress = gameState == "DOTA_GAMERULES_STATE_GAME_IN_PROGRESS"
	if !tc.gameInProgress || gameTime < 0 {
		return
	}

	// Track day/night for warnings
	tc.isDaytime = daytime

	// Skip if no time change
	if gameTime == tc.lastGameTime {
		return
	}

	// Check all timing events
	tc.checkCatapultWarning(gameTime)
	tc.checkCreepWaveWarning(gameTime)
	tc.checkDayNightWarning(gameTime)
	tc.checkStackTiming(gameTime)
	tc.checkGameMilestones(gameTime)

	tc.lastGameTime = gameTime
}

// checkCatapultWarning checks for upcoming catapult waves
func (tc *TimingConsumer) checkCatapultWarning(gameTime int64) {
	if !tc.isEventEnabled("catapult_warning") {
		return
	}

	cfg := tc.getTimingConfig("catapult_warning")
	if cfg == nil {
		return
	}

	firstSpawn := cfg["first_spawn"].(float64)
	interval := cfg["interval"].(float64)
	warningSeconds := cfg["warning_seconds"].(float64)

	// Calculate next catapult spawn
	var nextSpawn int64
	if gameTime < int64(firstSpawn) {
		nextSpawn = int64(firstSpawn)
	} else {
		elapsed := gameTime - int64(firstSpawn)
		spawns := elapsed / int64(interval)
		nextSpawn = int64(firstSpawn) + (spawns+1)*int64(interval)
	}

	// Check if we should warn
	if gameTime >= nextSpawn-int64(warningSeconds) && !tc.hasAlerted("catapult_warning", nextSpawn) {
		tc.handleEvent("catapult_warning", map[string]interface{}{
			"warning_seconds": nextSpawn - gameTime,
			"spawn_time":      nextSpawn,
			"current_time":    gameTime,
		})
		tc.lastAlertTime["catapult_warning"] = nextSpawn
	}
}

// checkCreepWaveWarning checks for upcoming creep waves
func (tc *TimingConsumer) checkCreepWaveWarning(gameTime int64) {
	if !tc.isEventEnabled("creep_wave_warning") {
		return
	}

	cfg := tc.getTimingConfig("creep_wave_warning")
	if cfg == nil {
		return
	}

	interval := cfg["interval"].(float64)
	warningSeconds := cfg["warning_seconds"].(float64)

	// Calculate next creep spawn (every 30 seconds)
	nextSpawn := ((gameTime / int64(interval)) + 1) * int64(interval)

	// Check if we should warn
	if gameTime >= nextSpawn-int64(warningSeconds) && !tc.hasAlerted("creep_wave_warning", nextSpawn) {
		tc.handleEvent("creep_wave_warning", map[string]interface{}{
			"warning_seconds": nextSpawn - gameTime,
			"spawn_time":      nextSpawn,
			"current_time":    gameTime,
		})
		tc.lastAlertTime["creep_wave_warning"] = nextSpawn
	}
}

// checkDayNightWarning checks for upcoming day/night transitions
func (tc *TimingConsumer) checkDayNightWarning(gameTime int64) {
	if !tc.isEventEnabled("day_night_warning") {
		return
	}

	cfg := tc.getTimingConfig("day_night_warning")
	if cfg == nil {
		return
	}

	cycleDuration := cfg["cycle_duration"].(float64)
	warningSeconds := cfg["warning_seconds"].(float64)

	// Day starts at 0:00, night at 5:00, day at 10:00, etc.
	// Day: 0-300, 600-900, 1200-1500...
	// Night: 300-600, 900-1200, 1500-1800...

	currentCycle := gameTime / int64(cycleDuration)
	nextTransition := (currentCycle + 1) * int64(cycleDuration)

	// Check if we should warn about transition
	if gameTime >= nextTransition-int64(warningSeconds) && tc.lastDayNightAlert != nextTransition {
		// Determine what's coming next
		isNightComing := (currentCycle % 2) == 0 // Even cycles (0,2,4) are day, going to night

		eventData := map[string]interface{}{
			"warning_seconds": nextTransition - gameTime,
			"transition_time": nextTransition,
			"current_time":    gameTime,
			"subkey":          "night",
		}

		if isNightComing {
			eventData["subkey"] = "night"
		} else {
			eventData["subkey"] = "day"
		}

		tc.handleEvent("day_night_warning", eventData)
		tc.lastDayNightAlert = nextTransition
	}
}

// checkStackTiming checks for neutral stack timing windows
func (tc *TimingConsumer) checkStackTiming(gameTime int64) {
	if !tc.isEventEnabled("stack_timing") {
		return
	}

	cfg := tc.getTimingConfig("stack_timing")
	if cfg == nil {
		return
	}

	startSecond := int64(cfg["start_second"].(float64))
	windowDuration := int64(cfg["window_duration"].(float64))

	// Get current minute and second
	currentMinute := gameTime / 60
	currentSecond := gameTime % 60

	// Check if we're in stack timing window (e.g., XX:35 to XX:40)
	if currentSecond >= startSecond && currentSecond < startSecond+windowDuration {
		// Check throttle (only alert once per minute)
		lastAlert, exists := tc.lastAlertTime["stack_timing"]
		if !exists || gameTime-lastAlert >= 60 {
			tc.handleEvent("stack_timing", map[string]interface{}{
				"minute":       currentMinute,
				"second":       currentSecond,
				"current_time": gameTime,
			})
			tc.lastAlertTime["stack_timing"] = gameTime
		}
	}
}

// checkGameMilestones checks for important game time milestones
func (tc *TimingConsumer) checkGameMilestones(gameTime int64) {
	milestones := []string{"game_milestone_10min", "game_milestone_20min", "game_milestone_30min"}

	for _, milestone := range milestones {
		if !tc.isEventEnabled(milestone) {
			continue
		}

		cfg := tc.getTimingConfig(milestone)
		if cfg == nil {
			continue
		}

		targetTime := int64(cfg["time"].(float64))

		// Check if we just passed this milestone
		if gameTime >= targetTime && tc.lastGameTime < targetTime {
			tc.handleEvent(milestone, map[string]interface{}{
				"time":         targetTime,
				"current_time": gameTime,
				"minutes":      targetTime / 60,
			})
			tc.lastAlertTime[milestone] = gameTime
		}
	}
}

// Helper methods

// isEventEnabled checks if an event type is enabled in config
func (tc *TimingConsumer) isEventEnabled(eventType string) bool {
	if config.Dynamic == nil {
		return true // Default to enabled if no config
	}

	path := fmt.Sprintf("timings.%s.enabled", eventType)
	return config.Dynamic.GetBool(path)
}

// getTimingConfig gets timing configuration for an event type
func (tc *TimingConsumer) getTimingConfig(eventType string) map[string]interface{} {
	if config.Dynamic == nil {
		return nil
	}

	path := fmt.Sprintf("timings.%s", eventType)
	cfg := config.Dynamic.Get(path)
	if cfg == nil {
		return nil
	}

	if configMap, ok := cfg.(map[string]interface{}); ok {
		return configMap
	}
	return nil
}

// hasAlerted checks if we already alerted for this spawn time
func (tc *TimingConsumer) hasAlerted(eventType string, spawnTime int64) bool {
	key := fmt.Sprintf("%s_%d", eventType, spawnTime)
	lastAlert, exists := tc.lastAlertTime[key]
	return exists && lastAlert == spawnTime
}

// handleEvent sends event to all handlers
func (tc *TimingConsumer) handleEvent(eventType string, data interface{}) {
	tc.logger.WithFields(logrus.Fields{
		"event_type": eventType,
		"data":       data,
	}).Debug("⏰ Timing event detected")

	// Send to all handlers
	for _, handler := range tc.handlers {
		handler.Handle(eventType, data)
	}
}

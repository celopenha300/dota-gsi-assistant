package consumers

import (
	"dota-gsi-server/internal/events"
	"dota-gsi-server/internal/handlers"

	"github.com/sirupsen/logrus"
	"github.com/tidwall/gjson"
)

// HeroConsumer processes hero-related events (deaths, health, mana, level)
type HeroConsumer struct {
	logger      *logrus.Entry
	lastDeaths  int64
	lastHealth  int64
	lastMana    int64
	lastLevel   int64
	eventChan   <-chan events.TickEvent
	stopChan    chan struct{}
	handlers    []handlers.Handler
}

// NewHeroConsumer creates a new hero consumer with handlers
func NewHeroConsumer(eventBus *events.EventBus, logger *logrus.Entry, handlerList []handlers.Handler) *HeroConsumer {
	return &HeroConsumer{
		logger:    logger,
		eventChan: eventBus.Subscribe(),
		stopChan:  make(chan struct{}),
		handlers:  handlerList,
	}
}

// Start begins consuming events
func (hc *HeroConsumer) Start() {
	go hc.consume()
	hc.logger.Info("🦸 HeroConsumer started")
}

// Stop stops the consumer
func (hc *HeroConsumer) Stop() {
	close(hc.stopChan)
	hc.logger.Info("🦸 HeroConsumer stopped")
}

// consume processes TickEvents and detects hero changes
func (hc *HeroConsumer) consume() {
	for {
		select {
		case event := <-hc.eventChan:
			hc.processHeroChanges(event)
		case <-hc.stopChan:
			return
		}
	}
}

// processHeroChanges extracts hero data and detects changes
func (hc *HeroConsumer) processHeroChanges(event events.TickEvent) {
	// Extract hero data using gjson (selective parsing)
	deaths := gjson.GetBytes(event.RawJSON, "player.deaths").Int()
	health := gjson.GetBytes(event.RawJSON, "hero.health_percent").Int()
	mana := gjson.GetBytes(event.RawJSON, "hero.mana_percent").Int()
	level := gjson.GetBytes(event.RawJSON, "hero.level").Int()

	// Check for death events (deaths increased)
	if deaths > hc.lastDeaths && hc.lastDeaths >= 0 {
		hc.handleEvent(handlers.EventHeroDeath, map[string]interface{}{
			"deaths":      deaths,
			"prev_deaths": hc.lastDeaths,
			"deaths_diff": deaths - hc.lastDeaths,
		})
	}

	// Check for low health (below 25%)
	if health > 0 && health <= 25 && hc.lastHealth > 25 {
		hc.handleEvent(handlers.EventHeroHealthLow, map[string]interface{}{
			"health":      health,
			"prev_health": hc.lastHealth,
		})
	}

	// Check for low mana (below 25%)
	if mana > 0 && mana <= 25 && hc.lastMana > 25 {
		hc.handleEvent(handlers.EventHeroManaLow, map[string]interface{}{
			"mana":      mana,
			"prev_mana": hc.lastMana,
		})
	}

	// Check for level up
	if level > hc.lastLevel && hc.lastLevel > 0 {
		hc.handleEvent(handlers.EventHeroLevelUp, map[string]interface{}{
			"level":      level,
			"prev_level": hc.lastLevel,
			"level_diff": level - hc.lastLevel,
		})
	}

	// Update last known values (only if we have valid data)
	if deaths >= 0 {
		hc.lastDeaths = deaths
	}
	if health > 0 {
		hc.lastHealth = health
	}
	if mana > 0 {
		hc.lastMana = mana
	}
	if level > 0 {
		hc.lastLevel = level
	}
}

// handleEvent sends event to all handlers
func (hc *HeroConsumer) handleEvent(eventType string, data interface{}) {
	hc.logger.WithFields(logrus.Fields{
		"event_type": eventType,
		"data":       data,
	}).Debug("🦸 Hero event detected")

	// Send to all handlers (VoiceHandler, etc.)
	for _, handler := range hc.handlers {
		handler.Handle(eventType, data)
	}
}

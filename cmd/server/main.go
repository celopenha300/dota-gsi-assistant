package main

import (
	"dota-gsi-server/internal/config"
	"dota-gsi-server/internal/consumers"
	"dota-gsi-server/internal/events"
	"dota-gsi-server/internal/handlers"
	"dota-gsi-server/internal/server"
	"dota-gsi-server/internal/utils"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// Initialize logger first
	utils.InitLogger()
	logger := utils.CreateLogger("main")

	logger.Info("🚀 Starting Dota 2 GSI Server - Event Streaming Architecture")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("❌ Failed to load configuration: %v", err)
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		log.Fatalf("❌ Invalid configuration: %v", err)
	}

	logger.WithField("port", cfg.Port).Info("📋 Configuration loaded")

	// Create EventBus
	bus := events.NewEventBus()

	// Create GSI Server
	gsiServer := server.NewGSIServer(cfg.Port, utils.CreateLogger("server"), bus)

	// Create VoiceHandler with proper error handling
	voiceHandler, err := handlers.NewVoiceHandler(
		cfg.ElevenLabsAPIKey,
		cfg.ElevenLabsVoiceID,
		cfg.VoiceCachePath,
		utils.CreateLogger("voice"),
	)
	if err != nil {
		log.Fatalf("❌ Failed to create voice handler: %v", err)
	}

	// Create ConsumerManager for organized consumer management
	consumerManager := consumers.NewConsumerManager(utils.CreateLogger("consumers"))
	
	// Add MapConsumer with VoiceHandler
	consumerManager.AddMapConsumer(bus, []handlers.Handler{voiceHandler})
	
	// Add HeroConsumer with VoiceHandler
	consumerManager.AddHeroConsumer(bus, []handlers.Handler{voiceHandler})
	
	// Future consumers can be added here:
	// consumerManager.AddAbilitiesConsumer(bus, []handlers.Handler{voiceHandler})
	// consumerManager.AddItemsConsumer(bus, []handlers.Handler{voiceHandler})

	// Start all consumers
	consumerManager.StartAll()

	// Start GSI Server in goroutine
	go func() {
		if err := gsiServer.Start(); err != nil {
			log.Fatalf("❌ Server failed: %v", err)
		}
	}()

	logger.Info("✅ All components started successfully")

	// Wait for interrupt signal
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	<-c
	logger.Info("🛑 Graceful shutdown initiated...")

	// Graceful shutdown
	logger.Info("🛑 Stopping consumers...")
	consumerManager.StopAll()

	logger.Info("🛑 Stopping GSI Server...")
	if err := gsiServer.Stop(); err != nil {
		logger.WithError(err).Error("❌ Error stopping GSI Server")
	}

	logger.Info("✅ Shutdown complete")
}

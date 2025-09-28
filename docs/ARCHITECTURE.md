# Dota 2 GSI Server - Event Streaming Architecture

## 🏗️ Architecture Overview

This project follows the **Go Standard Project Layout** with an **Event Streaming Architecture** using the Observer pattern.

### 🔄 Event Flow

```
GSI POST → GSIServer → EventBus → Domain Consumers → Handlers → Actions
```

## 📁 Project Structure

```
/server-go
├── /cmd
│   └── /server           # Entry point (main.go)
├── /internal             # Private application code
│   ├── /server          # HTTP server, routes, middlewares
│   ├── /events          # EventBus + TickEvent
│   ├── /consumers       # Domain consumers (Map, Hero, Abilities, Items)
│   ├── /handlers        # Action handlers (Voice, Log, Frontend, Analytics)
│   └── /utils           # Logger, helpers, utilities
├── /configs             # Configuration files (.env, .env.example)
├── /docs                # Documentation and diagrams
├── /debug               # GSI tick captures for analysis
├── /scripts             # Build, debug, deployment scripts
├── go.mod
├── go.sum
└── README.md
```

## 🎯 Components

### 🚪 GSIServer (Porteiro)
- **Responsibility**: Receive HTTP POST from Dota GSI and publish TickEvents
- **Location**: `/internal/server/`
- **Role**: Event Publisher

### 🎣 Domain Consumers (Pescadores)
- **MapConsumer**: Detects map changes (game_state, day/night, score)
- **HeroConsumer**: Detects hero changes (health, mana, death, level)
- **AbilitiesConsumer**: Detects ability changes (cooldowns, ultimate ready)
- **ItemsConsumer**: Detects item changes (TP ready, purchases)
- **Location**: `/internal/consumers/`
- **Role**: Domain Experts

### 🎵 Handlers (Ações)
- **VoiceHandler**: ElevenLabs TTS + beep audio playback
- **LogHandler**: Structured logging
- **FrontendHandler**: WebSocket to frontend
- **AnalyticsHandler**: Statistics and metrics
- **Location**: `/internal/handlers/`
- **Role**: Action Executors

### 📡 EventBus
- **Responsibility**: Broadcast TickEvents to all subscribers
- **Pattern**: Publisher-Subscriber with channels
- **Location**: `/internal/events/`

## 🎼 Main.go - The Maestro

The main function orchestrates all components:

```go
// Create EventBus
bus := events.NewEventBus()

// Create GSI Server (porteiro)
server := server.NewGSIServer(port, logger, bus)

// Create Handlers
voiceHandler := handlers.NewVoiceHandler(...)

// Create Domain Consumers
mapConsumer := consumers.NewMapConsumer(bus, logger, []handlers.Handler{
    voiceHandler,
})

// Start everything
mapConsumer.Start()
server.Start()
```

## 🚀 Benefits

1. **Separation of Concerns**: Each component has a single responsibility
2. **Modularity**: Easy to add new consumers and handlers
3. **Scalability**: Non-blocking event processing
4. **Testability**: Components are decoupled and testable
5. **Maintainability**: Clear structure and dependencies
6. **Extensibility**: New domains and actions can be added easily

## 🎯 Adding New Features

### New Domain Consumer
1. Create consumer in `/internal/consumers/`
2. Subscribe to EventBus
3. Parse relevant JSON fields with gjson
4. Detect domain changes
5. Call handlers with domain events

### New Handler
1. Create handler in `/internal/handlers/`
2. Implement `Handler` interface
3. Add to consumer's handler list
4. Process domain events as needed

## 🔧 Configuration

- Environment variables in `/configs/.env`
- Logger configuration in `/internal/utils/`
- Server configuration via environment variables

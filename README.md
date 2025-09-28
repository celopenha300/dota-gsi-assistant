# Dota 2 GSI Server - Event Streaming Architecture

A high-performance Dota 2 Game State Integration server built with Go, featuring **Event Streaming Architecture** with domain-specific consumers and pluggable handlers.

## Features

- **Event Streaming Architecture**: Modern publisher-subscriber pattern with EventBus
- **Domain Consumers**: Specialized consumers for Map, Hero, Abilities, and Items
- **Pluggable Handlers**: Modular handlers for Voice, Logging, Frontend, Analytics
- **ElevenLabs Voice Synthesis**: AI-powered Portuguese voice announcements
- **Selective JSON Parsing**: High-performance parsing with gjson
- **Go Standard Project Layout**: Professional project structure
- **Real-time Processing**: Non-blocking event processing with goroutines

## Architecture

### Event Flow
```
GSI POST → GSIServer → EventBus → Domain Consumers → Handlers → Actions
```

### Components
- **GSIServer**: HTTP server that publishes TickEvents
- **Domain Consumers**: Map, Hero, Abilities, Items specialists
- **Handlers**: Voice, Log, Frontend, Analytics actions
- **EventBus**: Publisher-subscriber event distribution

## Project Structure

Following **Go Standard Project Layout**:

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
├── /internal/config     # Configuration files (.env, .env.example, config.go)
├── /docs                # Documentation and diagrams
├── /debug               # GSI tick captures for analysis
├── /scripts             # Build, debug, deployment scripts
├── go.mod
├── go.sum
└── README.md
```

## Installation

### Prerequisites

- Go 1.21 or higher
- ElevenLabs API key (for voice features)

### Setup

1. **Clone and build**
   ```bash
   git clone <repository-url>
   cd server-go
   go mod download
   ```

2. **Configure environment**
   ```bash
   cp internal/config/.env.example internal/config/.env
   # Edit internal/config/.env with your settings
   ```

3. **Build**
   ```bash
   # Using build script
   chmod +x scripts/build.sh
   ./scripts/build.sh

   # Or manually
   go build -o dota-gsi-server ./cmd/server
   ```

## Configuration

Edit `internal/config/.env`:

```env
# Server Configuration
SERVER_PORT=3001

# Voice Configuration
ELEVENLABS_API_KEY=your_api_key_here
ELEVENLABS_VOICE_ID=your_voice_id_here
```

## Dota 2 GSI Setup

Create `gamestate_integration_yourname.cfg` in Dota 2 config directory:

**Windows**: `C:\Program Files (x86)\Steam\steamapps\common\dota 2 beta\game\dota\cfg\`

```json
{
    "uri"               "http://localhost:3001/gsi"
{{ ... }}
        "items"         "1"
    }
}
```

## Usage

### Start the Server

```bash
./dota-gsi-server
```

Output:
```
INFO[2024-01-01T12:00:00Z] Starting Dota 2 GSI Server - Event Streaming Architecture
INFO[2024-01-01T12:00:00Z] MapConsumer started
INFO[2024-01-01T12:00:00Z] Voice speaker initialized
INFO[2024-01-01T12:00:00Z] GSI Server starting - Event Publisher Only
```

### Voice Announcements

The server automatically announces:
- **Game State Changes**: "Seleção de heróis iniciada", "Partida em andamento"
- **Day/Night Cycle**: "Anoiteceu", "Amanheceu"
- **Score Changes**: "Radiant marcou!", "Dire marcou!"

## Development

### Adding New Domain Consumer

1. Create consumer in `/internal/consumers/`
2. Subscribe to EventBus
3. Parse JSON with gjson
4. Detect domain changes
5. Call handlers

Example:
```go
// HeroConsumer detects hero changes
type HeroConsumer struct {
    eventChan <-chan events.TickEvent
    handlers  []handlers.Handler
}

func (hc *HeroConsumer) processHeroChanges(event events.TickEvent) {
    health := gjson.GetBytes(event.RawJSON, "hero.health_percent").Int()
    
    if health < 25 {
        hc.handleEvent(handlers.EventHeroHealthLow, map[string]interface{}{
            "health": health,
        })
    }
}
```

### Adding New Handler

1. Create handler in `/internal/handlers/`
2. Implement `Handler` interface
3. Add to consumer's handler list

```go
type LogHandler struct {
    logger *logrus.Entry
}

func (lh *LogHandler) Handle(eventType string, data interface{}) {
    lh.logger.WithFields(logrus.Fields{
        "event": eventType,
        "data":  data,
    }).Info("Domain event occurred")
}
```

## Performance Benefits

- **Selective Parsing**: Only extracts needed JSON fields
- **Non-blocking**: Goroutines prevent blocking
- **Domain Focus**: Each consumer handles specific domain
- **Event Streaming**: Efficient publisher-subscriber pattern
- **Memory Efficient**: Raw JSON shared across consumers

## Voice System

- **ElevenLabs Integration**: High-quality Portuguese TTS
- **Audio Caching**: MP3 files cached locally
- **Beep Playback**: Cross-platform audio with gopxl/beep
- **Async Processing**: Non-blocking voice generation

## Documentation

- [Architecture Overview](docs/ARCHITECTURE.md)
- [API Documentation](docs/API.md)
- [Development Guide](docs/DEVELOPMENT.md)

## Contributing

1. Fork the repository
2. Create feature branch (`git checkout -b feature/amazing-feature`)
3. Follow Go Standard Project Layout
4. Add tests for new components
5. Submit Pull Request

## License

MIT License - see [LICENSE](LICENSE) file for details.

## Acknowledgments

- **Go Community** for Standard Project Layout
- **ElevenLabs** for voice synthesis API
- **gopxl/beep** for cross-platform audio
- **tidwall/gjson** for fast JSON parsing
- **Valve Corporation** for Dota 2 GSI system

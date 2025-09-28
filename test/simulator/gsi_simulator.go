package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/tidwall/gjson"
)

// GSITick represents a single GSI tick file
type GSITick struct {
	Filename string
	Data     []byte
	GameTime int64
}

// Simulator replays GSI ticks from JSON files
type Simulator struct {
	logger       *logrus.Logger
	serverURL    string
	ticksPath    string
	ticks        []GSITick
	tickInterval time.Duration
}

// NewSimulator creates a new GSI simulator
func NewSimulator(serverURL, ticksPath string, tickInterval time.Duration) *Simulator {
	logger := logrus.New()
	logger.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
		ForceColors:   true,
	})
	logger.SetLevel(logrus.InfoLevel)

	return &Simulator{
		logger:       logger,
		serverURL:    serverURL,
		ticksPath:    ticksPath,
		tickInterval: tickInterval,
	}
}

// LoadTicks loads all JSON files from the ticks directory
func (s *Simulator) LoadTicks() error {
	files, err := filepath.Glob(filepath.Join(s.ticksPath, "*.json"))
	if err != nil {
		return fmt.Errorf("failed to list JSON files: %w", err)
	}

	if len(files) == 0 {
		return fmt.Errorf("no JSON files found in %s", s.ticksPath)
	}

	s.logger.WithField("count", len(files)).Info("📂 Loading GSI tick files")

	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			s.logger.WithError(err).Warnf("Failed to read %s", file)
			continue
		}

		// Validate JSON
		if !json.Valid(data) {
			s.logger.Warnf("Invalid JSON in file %s", file)
			continue
		}

		filename := filepath.Base(file)
		gameTime := gjson.GetBytes(data, "map.game_time").Int()

		tick := GSITick{
			Filename: filename,
			Data:     data,
			GameTime: gameTime,
		}

		s.ticks = append(s.ticks, tick)
	}

	// Sort ticks by filename (which should be ordered 01_, 02_, etc.)
	sort.Slice(s.ticks, func(i, j int) bool {
		return s.ticks[i].Filename < s.ticks[j].Filename
	})

	s.logger.WithField("loaded", len(s.ticks)).Info("✅ Tick files loaded and sorted")
	return nil
}

// SimulateMatch sends all ticks to the GSI server
func (s *Simulator) SimulateMatch() error {
	if len(s.ticks) == 0 {
		return fmt.Errorf("no ticks loaded")
	}

	s.logger.Info("🎮 Starting Dota 2 match simulation")
	s.logger.WithFields(logrus.Fields{
		"server":   s.serverURL,
		"ticks":    len(s.ticks),
		"interval": s.tickInterval,
	}).Info("📊 Simulation parameters")

	for i, tick := range s.ticks {
		// Parse JSON to show game info
		jsonData := gjson.ParseBytes(tick.Data)
		gameState := jsonData.Get("map.game_state").String()
		gameTime := jsonData.Get("map.game_time").Int()
		heroHealth := jsonData.Get("hero.health_percent").Int()
		heroLevel := jsonData.Get("hero.level").Int()
		playerDeaths := jsonData.Get("player.deaths").Int()
		radiantScore := jsonData.Get("map.radiant_score").Int()
		direScore := jsonData.Get("map.dire_score").Int()
		daytime := jsonData.Get("map.daytime").Bool()

		// Format game time
		var timeStr string
		if gameTime < 0 {
			timeStr = fmt.Sprintf("-%d:%02d", (-gameTime)/60, (-gameTime)%60)
		} else {
			timeStr = fmt.Sprintf("%d:%02d", gameTime/60, gameTime%60)
		}

		// Format game state
		stateStr := s.formatGameState(gameState)

		// Day/night indicator
		dayNightStr := "☀️"
		if !daytime {
			dayNightStr = "🌙"
		}

		s.logger.WithFields(logrus.Fields{
			"tick":   fmt.Sprintf("%d/%d", i+1, len(s.ticks)),
			"file":   tick.Filename,
			"time":   timeStr,
			"state":  stateStr,
			"day":    dayNightStr,
			"health": heroHealth,
			"level":  heroLevel,
			"deaths": playerDeaths,
			"score":  fmt.Sprintf("%d-%d", radiantScore, direScore),
		}).Info("📡 Sending tick")

		// Send to GSI server
		if err := s.sendTick(tick.Data); err != nil {
			s.logger.WithError(err).Error("❌ Failed to send tick")
		} else {
			s.logger.Debug("✅ Tick sent successfully")
		}

		// Wait before next tick (except for last one)
		if i < len(s.ticks)-1 {
			time.Sleep(s.tickInterval)
		}
	}

	s.logger.Info("✅ Match simulation complete")
	return nil
}

// sendTick sends a single tick to the GSI server
func (s *Simulator) sendTick(data []byte) error {
	resp, err := http.Post(s.serverURL, "application/json", bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("server returned %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// formatGameState returns a human-readable game state
func (s *Simulator) formatGameState(state string) string {
	switch state {
	case "DOTA_GAMERULES_STATE_HERO_SELECTION":
		return "PICK"
	case "DOTA_GAMERULES_STATE_STRATEGY_TIME":
		return "STRATEGY"
	case "DOTA_GAMERULES_STATE_PRE_GAME":
		return "PRE_GAME"
	case "DOTA_GAMERULES_STATE_GAME_IN_PROGRESS":
		return "PLAYING"
	case "DOTA_GAMERULES_STATE_POST_GAME":
		return "POST_GAME"
	default:
		return strings.TrimPrefix(state, "DOTA_GAMERULES_STATE_")
	}
}

// PrintTickSummary shows a summary of loaded ticks
func (s *Simulator) PrintTickSummary() {
	if len(s.ticks) == 0 {
		s.logger.Warn("No ticks loaded")
		return
	}

	s.logger.Info("📋 Tick Summary:")
	for i, tick := range s.ticks {
		jsonData := gjson.ParseBytes(tick.Data)
		gameTime := jsonData.Get("map.game_time").Int()
		gameState := jsonData.Get("map.game_state").String()
		heroLevel := jsonData.Get("hero.level").Int()

		var timeStr string
		if gameTime < 0 {
			timeStr = fmt.Sprintf("-%d:%02d", (-gameTime)/60, (-gameTime)%60)
		} else {
			timeStr = fmt.Sprintf("%d:%02d", gameTime/60, gameTime%60)
		}

		fmt.Printf("  %d. %-25s | %8s | %-12s | Lv.%d\n",
			i+1, tick.Filename, timeStr, s.formatGameState(gameState), heroLevel)
	}
}

func main() {
	// Parse command line flags
	serverURL := flag.String("server", "http://localhost:3001/gsi", "GSI server URL")
	ticksPath := flag.String("path", "./match_ticks", "Path to JSON tick files")
	interval := flag.Duration("interval", 800*time.Millisecond, "Interval between ticks")
	summary := flag.Bool("summary", false, "Show tick summary and exit")
	verbose := flag.Bool("v", false, "Verbose output")

	flag.Parse()

	// Create simulator
	sim := NewSimulator(*serverURL, *ticksPath, *interval)

	if *verbose {
		sim.logger.SetLevel(logrus.DebugLevel)
	}

	// Load tick files
	if err := sim.LoadTicks(); err != nil {
		sim.logger.WithError(err).Fatal("Failed to load ticks")
	}

	// Show summary if requested
	if *summary {
		sim.PrintTickSummary()
		return
	}

	// Check if server is reachable
	sim.logger.WithField("server", *serverURL).Info("🔍 Testing server connection")
	if resp, err := http.Get(strings.Replace(*serverURL, "/gsi", "/health", 1)); err == nil {
		resp.Body.Close()
		if resp.StatusCode == 200 {
			sim.logger.Info("✅ Server is reachable")
		} else {
			sim.logger.Warnf("⚠️ Server returned status %d", resp.StatusCode)
		}
	} else {
		sim.logger.WithError(err).Warn("⚠️ Could not reach server (will try anyway)")
	}

	// Simulate the match
	if err := sim.SimulateMatch(); err != nil {
		sim.logger.WithError(err).Fatal("Simulation failed")
	}
}

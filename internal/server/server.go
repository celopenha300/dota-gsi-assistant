package server

import (
	"context"
	"dota-gsi-server/internal/events"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

// GSIServer handles HTTP requests and publishes TickEvents
type GSIServer struct {
	eventBus *events.EventBus
	logger   *logrus.Entry
	port     int
	server   *http.Server
}

// NewGSIServer creates a new GSI server with event streaming
func NewGSIServer(port int, logger *logrus.Entry, eventBus *events.EventBus) *GSIServer {
	return &GSIServer{
		eventBus: eventBus,
		logger:   logger,
		port:     port,
	}
}

// Start starts the HTTP server (only HTTP, no consumers)
func (s *GSIServer) Start() error {
	// Setup HTTP routes
	router := mux.NewRouter()
	router.HandleFunc("/gsi", s.handleGSI).Methods("POST")
	router.HandleFunc("/health", s.handleHealth).Methods("GET")

	// Add CORS middleware
	router.Use(s.corsMiddleware)

	// Create HTTP server
	s.server = &http.Server{
		Addr:    fmt.Sprintf(":%d", s.port),
		Handler: router,
	}

	s.logger.WithField("port", s.port).Info("🚀 GSI Server starting - Event Publisher Only")

	return s.server.ListenAndServe()
}

// Stop gracefully shuts down the HTTP server
func (s *GSIServer) Stop() error {
	if s.server == nil {
		return nil
	}

	s.logger.Info("🛑 Shutting down GSI Server...")
	
	// Create context with timeout for graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return s.server.Shutdown(ctx)
}

// handleGSI processes GSI POST requests and publishes TickEvents
func (s *GSIServer) handleGSI(w http.ResponseWriter, r *http.Request) {
	// Read raw JSON body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		s.logger.WithError(err).Error("Failed to read GSI body")
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Create TickEvent with raw JSON
	tickEvent := events.TickEvent{
		RawJSON: body,
		Time:    time.Now(),
	}

	// Publish to event bus - all consumers will receive it
	s.eventBus.Publish(tickEvent)

	s.logger.WithField("size", len(body)).Debug("📡 GSI tick published to event bus")

	w.WriteHeader(http.StatusOK)
}

// handleHealth returns server health status
func (s *GSIServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "healthy", "architecture": "event-streaming"}`))
}

// corsMiddleware adds CORS headers
func (s *GSIServer) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

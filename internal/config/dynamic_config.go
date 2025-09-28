package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"text/template"

	"github.com/fsnotify/fsnotify"
	"github.com/sirupsen/logrus"
)

// DynamicConfig holds all runtime configuration
type DynamicConfig struct {
	mu            sync.RWMutex
	configPath    string
	messagesPath  string
	config        map[string]interface{}
	messages      map[string]interface{}
	watcher       *fsnotify.Watcher
	logger        *logrus.Entry
	changeCallbacks []func()
}

// Global instance
var Dynamic *DynamicConfig

// InitDynamicConfig initializes the dynamic configuration system
func InitDynamicConfig(configDir string, logger *logrus.Entry) (*DynamicConfig, error) {
	dc := &DynamicConfig{
		configPath:    filepath.Join(configDir, "config.json"),
		messagesPath:  filepath.Join(configDir, "messages.json"),
		logger:        logger,
		config:        make(map[string]interface{}),
		messages:      make(map[string]interface{}),
		changeCallbacks: make([]func(), 0),
	}

	// Load initial configuration
	if err := dc.loadConfig(); err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	if err := dc.loadMessages(); err != nil {
		return nil, fmt.Errorf("failed to load messages: %w", err)
	}

	// Setup file watcher for hot reload
	if err := dc.setupWatcher(); err != nil {
		logger.WithError(err).Warn("Hot reload disabled")
	}

	Dynamic = dc
	logger.Info("🔧 Dynamic configuration initialized with hot reload")
	return dc, nil
}

// loadConfig loads the configuration file
func (dc *DynamicConfig) loadConfig() error {
	data, err := os.ReadFile(dc.configPath)
	if err != nil {
		return err
	}

	var newConfig map[string]interface{}
	if err := json.Unmarshal(data, &newConfig); err != nil {
		return err
	}

	dc.mu.Lock()
	dc.config = newConfig
	dc.mu.Unlock()

	dc.logger.Info("📋 Configuration loaded")
	return nil
}

// loadMessages loads the messages file
func (dc *DynamicConfig) loadMessages() error {
	data, err := os.ReadFile(dc.messagesPath)
	if err != nil {
		return err
	}

	var newMessages map[string]interface{}
	if err := json.Unmarshal(data, &newMessages); err != nil {
		return err
	}

	dc.mu.Lock()
	dc.messages = newMessages
	dc.mu.Unlock()

	dc.logger.Info("💬 Messages loaded")
	return nil
}

// setupWatcher sets up file watching for hot reload
func (dc *DynamicConfig) setupWatcher() error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}

	dc.watcher = watcher

	// Watch config files
	if err := watcher.Add(dc.configPath); err != nil {
		return err
	}
	if err := watcher.Add(dc.messagesPath); err != nil {
		return err
	}

	// Start watching in background
	go dc.watchFiles()

	return nil
}

// watchFiles watches for file changes and reloads configuration
func (dc *DynamicConfig) watchFiles() {
	for {
		select {
		case event, ok := <-dc.watcher.Events:
			if !ok {
				return
			}
			if event.Op&fsnotify.Write == fsnotify.Write {
				dc.logger.WithField("file", filepath.Base(event.Name)).Info("🔄 File change detected")
				
				// Reload the appropriate file
				if event.Name == dc.configPath {
					if err := dc.loadConfig(); err != nil {
						dc.logger.WithError(err).Error("Failed to reload config")
					} else {
						dc.notifyCallbacks()
					}
				} else if event.Name == dc.messagesPath {
					if err := dc.loadMessages(); err != nil {
						dc.logger.WithError(err).Error("Failed to reload messages")
					}
				}
			}
		case err, ok := <-dc.watcher.Errors:
			if !ok {
				return
			}
			dc.logger.WithError(err).Error("Watcher error")
		}
	}
}

// Get retrieves a configuration value by path (e.g., "alerts.low_health_threshold")
func (dc *DynamicConfig) Get(path string) interface{} {
	dc.mu.RLock()
	defer dc.mu.RUnlock()

	// Navigate through the config map
	keys := splitPath(path)
	current := dc.config

	for i, key := range keys {
		if i == len(keys)-1 {
			// Last key, return the value
			if m, ok := current[key]; ok {
				return m
			}
			return nil
		}

		// Navigate deeper
		if m, ok := current[key].(map[string]interface{}); ok {
			current = m
		} else {
			return nil
		}
	}

	return nil
}

// GetInt retrieves an integer configuration value
func (dc *DynamicConfig) GetInt(path string) int {
	val := dc.Get(path)
	if val == nil {
		return 0
	}

	switch v := val.(type) {
	case float64:
		return int(v)
	case int:
		return v
	default:
		return 0
	}
}

// GetBool retrieves a boolean configuration value
func (dc *DynamicConfig) GetBool(path string) bool {
	val := dc.Get(path)
	if val == nil {
		return false
	}

	if b, ok := val.(bool); ok {
		return b
	}
	return false
}

// GetString retrieves a string configuration value
func (dc *DynamicConfig) GetString(path string) string {
	val := dc.Get(path)
	if val == nil {
		return ""
	}

	if s, ok := val.(string); ok {
		return s
	}
	return fmt.Sprintf("%v", val)
}

// GetMessage retrieves a message template by key and renders it with data
func (dc *DynamicConfig) GetMessage(key string, data map[string]interface{}) string {
	dc.mu.RLock()
	defer dc.mu.RUnlock()

	// Get message template
	msgTemplate := dc.getMessageTemplate(key, data)
	if msgTemplate == "" {
		return key // Fallback to key if no template found
	}

	// Merge config values into data
	mergedData := dc.mergeConfigData(data)

	// Render template
	tmpl, err := template.New("msg").Parse(msgTemplate)
	if err != nil {
		dc.logger.WithError(err).Error("Failed to parse template")
		return msgTemplate
	}

	var result string
	buf := new(bytes.Buffer)
	if err := tmpl.Execute(buf, mergedData); err != nil {
		dc.logger.WithError(err).Error("Failed to render template")
		return msgTemplate
	}
	result = buf.String()

	return result
}

// getMessageTemplate retrieves the raw message template
func (dc *DynamicConfig) getMessageTemplate(key string, data map[string]interface{}) string {
	// Navigate through messages map
	keys := splitPath(key)
	current := dc.messages

	for i, k := range keys {
		if i == len(keys)-1 {
			// Last key
			if msg, ok := current[k]; ok {
				// Check if it's a nested structure (for game_state_change, etc.)
				if msgMap, ok := msg.(map[string]interface{}); ok {
					// Look for a subkey in the data
					if subKey, exists := data["subkey"]; exists {
						if subMsg, ok := msgMap[subKey.(string)]; ok {
							return subMsg.(string)
						}
					}
				}
				// Simple string message
				if s, ok := msg.(string); ok {
					return s
				}
			}
		} else {
			// Navigate deeper
			if m, ok := current[k].(map[string]interface{}); ok {
				current = m
			} else {
				break
			}
		}
	}

	return ""
}

// mergeConfigData merges config values into the data map
func (dc *DynamicConfig) mergeConfigData(data map[string]interface{}) map[string]interface{} {
	merged := make(map[string]interface{})
	
	// Copy original data
	for k, v := range data {
		merged[k] = v
	}

	// Add all alert thresholds
	if alerts, ok := dc.config["alerts"].(map[string]interface{}); ok {
		for k, v := range alerts {
			merged[k] = v
		}
	}

	return merged
}

// OnChange registers a callback for configuration changes
func (dc *DynamicConfig) OnChange(callback func()) {
	dc.mu.Lock()
	defer dc.mu.Unlock()
	dc.changeCallbacks = append(dc.changeCallbacks, callback)
}

// notifyCallbacks notifies all registered callbacks of configuration changes
func (dc *DynamicConfig) notifyCallbacks() {
	dc.mu.RLock()
	callbacks := dc.changeCallbacks
	dc.mu.RUnlock()

	for _, callback := range callbacks {
		go callback()
	}
}

// Close closes the file watcher
func (dc *DynamicConfig) Close() error {
	if dc.watcher != nil {
		return dc.watcher.Close()
	}
	return nil
}

// splitPath splits a configuration path into keys
func splitPath(path string) []string {
	var keys []string
	current := ""
	
	for _, ch := range path {
		if ch == '.' {
			if current != "" {
				keys = append(keys, current)
				current = ""
			}
		} else {
			current += string(ch)
		}
	}
	
	if current != "" {
		keys = append(keys, current)
	}
	
	return keys
}

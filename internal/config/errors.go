package config

import "errors"

var (
	// ErrMissingVoiceID is returned when API key is provided but voice ID is missing
	ErrMissingVoiceID = errors.New("ELEVENLABS_VOICE_ID is required when ELEVENLABS_API_KEY is provided")
)

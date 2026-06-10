package config_test

import (
	"testing"

	"github.com/callerz/callerz/internal/config"
)

func TestLoadDefaults(t *testing.T) {
	cfg := config.Load()
	if cfg.Port != "8080" {
		t.Fatalf("expected port 8080, got %s", cfg.Port)
	}
	if cfg.MaxRoomParticipants < 1 {
		t.Fatal("expected positive max participants")
	}
}

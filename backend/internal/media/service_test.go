package media_test

import (
	"testing"

	"github.com/callerz/callerz/internal/config"
	"github.com/callerz/callerz/internal/media"
)

func TestRecommendMode(t *testing.T) {
	if media.RecommendMode(2) != "p2p" {
		t.Fatal("expected p2p for 2 participants")
	}
	if media.RecommendMode(10) != "sfu" {
		t.Fatal("expected sfu for 10 participants")
	}
}

func TestICEConfig(t *testing.T) {
	cfg := config.Load()
	svc := media.NewService(cfg)
	ice := svc.ICEConfig()
	if len(ice.ICEServers) == 0 {
		t.Fatal("expected at least one ICE server")
	}
}

package media

import (
	"github.com/callerz/callerz/internal/config"
	"github.com/callerz/callerz/internal/models"
)

type Service struct {
	cfg *config.Config
}

func NewService(cfg *config.Config) *Service {
	return &Service{cfg: cfg}
}

func (s *Service) ICEConfig() models.ICEConfig {
	servers := []models.ICEServer{}

	if len(s.cfg.STUNURLs) > 0 {
		servers = append(servers, models.ICEServer{URLs: s.cfg.STUNURLs})
	}

	if s.cfg.TURNURL != "" {
		servers = append(servers, models.ICEServer{
			URLs:       []string{s.cfg.TURNURL},
			Username:   s.cfg.TURNUsername,
			Credential: s.cfg.TURNPassword,
		})
	}

	return models.ICEConfig{
		ICETransportPolicy: "all",
		ICEServers:         servers,
	}
}

// RecommendMode returns p2p or sfu based on participant count.
func RecommendMode(participantCount int) string {
	if participantCount <= 4 {
		return "p2p"
	}
	if participantCount <= 8 {
		return "p2p_simulcast"
	}
	return "sfu"
}

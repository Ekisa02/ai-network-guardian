package core

import (
	"fmt"

	"github.com/example/ai-network-guardian/internal/ai"
	"github.com/example/ai-network-guardian/internal/store"
	"gorm.io/gorm"
)

type Service struct {
	db     *gorm.DB
	scorer *ai.Scorer
}

func NewService(db *gorm.DB, scorer *ai.Scorer) *Service {
	return &Service{db: db, scorer: scorer}
}

// IngestFlow persists a flow, scores it, and triggers an alert if above any policy
func (s *Service) IngestFlow(f *store.Flow) (*store.Alert, error) {
	if err := s.db.Create(f).Error; err != nil {
		return nil, err
	}

	score := s.scorer.Score(f.Bytes, f.Packets)

	var policies []store.Policy
	if err := s.db.Find(&policies).Error; err != nil {
		return nil, err
	}

	// default policy
	threshold := 75.0
	action := "log"
	for _, p := range policies {
		if p.Threshold < threshold {
			threshold = p.Threshold
			action = p.Action
		}
	}

	if score >= threshold {
		alert := &store.Alert{FlowID: f.ID, Score: score, Severity: severityFor(score), Message: fmt.Sprintf("Anomalous flow (score=%.2f)", score)}
		if err := s.db.Create(alert).Error; err != nil {
			return nil, err
		}
		// action could dispatch to integrations; omitted for brevity
		_ = action
		return alert, nil
	}
	return nil, nil
}

func severityFor(score float64) string {
	switch {
	case score >= 90:
		return "critical"
	case score >= 75:
		return "high"
	case score >= 50:
		return "medium"
	default:
		return "low"
	}
}

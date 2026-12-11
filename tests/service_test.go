package tests

import (
	"testing"

	"github.com/example/ai-network-guardian/internal/ai"
	"github.com/example/ai-network-guardian/internal/core"
	"github.com/example/ai-network-guardian/internal/store"
)

func TestIngestAndAlert(t *testing.T) {
	db, err := store.New("file::memory:?cache=shared")
	if err != nil {
		t.Fatalf("db init: %v", err)
	}

	scorer := ai.NewScorer()
	svc := core.NewService(db, scorer)

	// create a strict policy to force alert
	p := store.Policy{Name: "strict", Threshold: 10.0, Action: "log"}
	if err := db.Create(&p).Error; err != nil {
		t.Fatalf("create policy: %v", err)
	}

	f := &store.Flow{SrcIP: "10.0.0.1", DstIP: "8.8.8.8", Bytes: 100000, Packets: 1, Proto: "TCP"}
	alert, err := svc.IngestFlow(f)
	if err != nil {
		t.Fatalf("ingest: %v", err)
	}
	if alert == nil {
		t.Fatalf("expected alert but got nil")
	}
}

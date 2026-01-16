package usage

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	coreusage "github.com/router-for-me/CLIProxyAPI/v6/sdk/cliproxy/usage"
)

func TestPersistenceWriteAndLoad(t *testing.T) {
	stats := NewRequestStatistics()
	stats.Record(context.Background(), coreusage.Record{
		APIKey:      "api-key",
		Model:       "model-a",
		RequestedAt: time.Now().Add(-time.Minute),
		Detail: coreusage.Detail{
			InputTokens:  10,
			OutputTokens: 5,
		},
	})

	manager := NewPersistenceManager(stats)
	root := t.TempDir()
	cfg := persistenceConfig{
		dir:       filepath.Join(root, "usage"),
		filePath:  filepath.Join(root, "usage", defaultUsagePersistenceFileName),
		interval:  time.Second,
		retention: 365 * 24 * time.Hour,
	}

	if err := manager.persistOnce(cfg); err != nil {
		t.Fatalf("persistOnce failed: %v", err)
	}
	if _, err := os.Stat(cfg.filePath); err != nil {
		t.Fatalf("expected snapshot file to exist: %v", err)
	}

	restored := NewRequestStatistics()
	restoreManager := NewPersistenceManager(restored)
	if err := restoreManager.loadSnapshot(cfg); err != nil {
		t.Fatalf("loadSnapshot failed: %v", err)
	}
	snapshot := restored.Snapshot()
	if snapshot.TotalRequests != 1 {
		t.Fatalf("expected 1 request, got %d", snapshot.TotalRequests)
	}
	apiSnapshot, ok := snapshot.APIs["api-key"]
	if !ok || len(apiSnapshot.Models) != 1 {
		t.Fatalf("expected api-key model data to be restored")
	}
}

func TestPersistenceRetention(t *testing.T) {
	stats := NewRequestStatistics()
	now := time.Now()
	stats.Record(context.Background(), coreusage.Record{
		APIKey:      "api-key",
		Model:       "model-a",
		RequestedAt: now.Add(-48 * time.Hour),
		Detail: coreusage.Detail{
			InputTokens: 5,
		},
	})
	stats.Record(context.Background(), coreusage.Record{
		APIKey:      "api-key",
		Model:       "model-a",
		RequestedAt: now.Add(-2 * time.Hour),
		Detail: coreusage.Detail{
			InputTokens: 7,
		},
	})

	manager := NewPersistenceManager(stats)
	root := t.TempDir()
	cfg := persistenceConfig{
		dir:       filepath.Join(root, "usage"),
		filePath:  filepath.Join(root, "usage", defaultUsagePersistenceFileName),
		interval:  time.Second,
		retention: 24 * time.Hour,
	}

	if err := manager.persistOnce(cfg); err != nil {
		t.Fatalf("persistOnce failed: %v", err)
	}
	payload, err := readPersistencePayload(cfg.filePath)
	if err != nil {
		t.Fatalf("readPersistencePayload failed: %v", err)
	}
	if payload.Usage.TotalRequests != 1 {
		t.Fatalf("expected 1 retained request, got %d", payload.Usage.TotalRequests)
	}
	apiSnapshot, ok := payload.Usage.APIs["api-key"]
	if !ok || len(apiSnapshot.Models) != 1 {
		t.Fatalf("expected retained model data to be present")
	}
	for _, modelSnapshot := range apiSnapshot.Models {
		if len(modelSnapshot.Details) != 1 {
			t.Fatalf("expected 1 retained detail, got %d", len(modelSnapshot.Details))
		}
	}
}

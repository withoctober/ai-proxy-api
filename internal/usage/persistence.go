package usage

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/router-for-me/CLIProxyAPI/v6/internal/config"
	"github.com/router-for-me/CLIProxyAPI/v6/internal/util"
	log "github.com/sirupsen/logrus"
)

const (
	persistenceVersion                  = 1
	defaultPersistenceIntervalSeconds   = 60
	defaultUsageRetentionDays           = 365
	defaultUsagePersistenceFileName     = "usage.json"
)

type persistencePayload struct {
	Version    int                `json:"version"`
	ExportedAt time.Time          `json:"exported_at"`
	Usage      StatisticsSnapshot `json:"usage"`
}

type persistenceConfig struct {
	dir       string
	filePath  string
	interval  time.Duration
	retention time.Duration
}

// PersistenceManager persists usage snapshots on a schedule and loads them on startup.
type PersistenceManager struct {
	stats   *RequestStatistics
	mu      sync.Mutex
	writeMu sync.Mutex
	cancel  context.CancelFunc
	running bool
	config  persistenceConfig
}

var defaultPersistenceManager = NewPersistenceManager(GetRequestStatistics())

// NewPersistenceManager constructs a persistence manager for the provided statistics store.
func NewPersistenceManager(stats *RequestStatistics) *PersistenceManager {
	return &PersistenceManager{stats: stats}
}

// ConfigurePersistence derives persistence settings from config and applies them to the default manager.
func ConfigurePersistence(cfg *config.Config, configPath string) {
	if cfg == nil || !cfg.UsageStatisticsEnabled {
		defaultPersistenceManager.stop(false)
		return
	}
	persistenceCfg, ok := buildPersistenceConfig(cfg, configPath)
	if !ok {
		defaultPersistenceManager.stop(false)
		return
	}
	defaultPersistenceManager.Configure(persistenceCfg)
}

// StopPersistence stops the default persistence manager and flushes a final snapshot.
func StopPersistence() { defaultPersistenceManager.stop(true) }

// Configure applies a new persistence configuration and restarts the scheduler when needed.
func (m *PersistenceManager) Configure(cfg persistenceConfig) {
	if m == nil {
		return
	}
	m.mu.Lock()
	if m.running && m.config == cfg {
		m.mu.Unlock()
		return
	}
	cancel := m.cancel
	m.cancel = nil
	m.running = false
	m.mu.Unlock()
	if cancel != nil {
		cancel()
	}

	if err := m.loadSnapshot(cfg); err != nil {
		log.WithError(err).Warn("usage persistence: failed to load snapshot")
	}

	ctx, ctxCancel := context.WithCancel(context.Background())
	m.mu.Lock()
	m.config = cfg
	m.cancel = ctxCancel
	m.running = true
	m.mu.Unlock()
	go m.run(ctx, cfg)
}

func (m *PersistenceManager) stop(flush bool) {
	if m == nil {
		return
	}
	m.mu.Lock()
	cancel := m.cancel
	cfg := m.config
	running := m.running
	m.cancel = nil
	m.running = false
	m.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if flush && running {
		if err := m.persistOnce(cfg); err != nil {
			log.WithError(err).Warn("usage persistence: failed to flush snapshot")
		}
	}
}

func (m *PersistenceManager) run(ctx context.Context, cfg persistenceConfig) {
	ticker := time.NewTicker(cfg.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := m.persistOnce(cfg); err != nil {
				log.WithError(err).Warn("usage persistence: failed to persist snapshot")
			}
		}
	}
}

func (m *PersistenceManager) persistOnce(cfg persistenceConfig) error {
	if m == nil || m.stats == nil {
		return nil
	}
	if !StatisticsEnabled() {
		return nil
	}
	m.writeMu.Lock()
	defer m.writeMu.Unlock()

	var cutoff time.Time
	if cfg.retention > 0 {
		cutoff = time.Now().Add(-cfg.retention)
	}
	snapshot := m.stats.SnapshotWithRetention(cutoff)
	payload := persistencePayload{
		Version:    persistenceVersion,
		ExportedAt: time.Now().UTC(),
		Usage:      snapshot,
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(cfg.dir, 0o700); err != nil {
		return err
	}
	tmpFile, err := os.CreateTemp(cfg.dir, "usage-*.json")
	if err != nil {
		return err
	}
	tmpName := tmpFile.Name()
	removeTemp := true
	defer func() {
		if removeTemp {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		return err
	}
	if err := tmpFile.Sync(); err != nil {
		_ = tmpFile.Close()
		return err
	}
	if err := tmpFile.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, cfg.filePath); err != nil {
		if removeErr := os.Remove(cfg.filePath); removeErr == nil {
			if errRetry := os.Rename(tmpName, cfg.filePath); errRetry == nil {
				removeTemp = false
				return nil
			}
		}
		return err
	}
	removeTemp = false
	return nil
}

func (m *PersistenceManager) loadSnapshot(cfg persistenceConfig) error {
	if m == nil || m.stats == nil {
		return nil
	}
	payload, err := readPersistencePayload(cfg.filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	if payload.Version != 0 && payload.Version != persistenceVersion {
		return errors.New("usage persistence: unsupported snapshot version")
	}
	snapshot := payload.Usage
	if cfg.retention > 0 {
		cutoff := time.Now().Add(-cfg.retention)
		snapshot = pruneSnapshot(snapshot, cutoff)
	}
	result := m.stats.MergeSnapshot(snapshot)
	if result.Added > 0 || result.Skipped > 0 {
		log.Debugf("usage persistence: loaded snapshot (added=%d skipped=%d)", result.Added, result.Skipped)
	}
	return nil
}

func readPersistencePayload(path string) (persistencePayload, error) {
	var payload persistencePayload
	data, err := os.ReadFile(path)
	if err != nil {
		return payload, err
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return payload, err
	}
	return payload, nil
}

func buildPersistenceConfig(cfg *config.Config, configPath string) (persistenceConfig, bool) {
	if cfg == nil {
		return persistenceConfig{}, false
	}
	interval := cfg.UsagePersistenceIntervalSeconds
	if interval <= 0 {
		interval = defaultPersistenceIntervalSeconds
	}
	retentionDays := cfg.UsageRetentionDays
	if retentionDays <= 0 {
		retentionDays = defaultUsageRetentionDays
	}
	baseDir := resolvePersistenceBaseDir(cfg, configPath)
	if baseDir == "" {
		return persistenceConfig{}, false
	}
	usageDir := filepath.Join(baseDir, "usage")
	return persistenceConfig{
		dir:       usageDir,
		filePath:  filepath.Join(usageDir, defaultUsagePersistenceFileName),
		interval:  time.Duration(interval) * time.Second,
		retention: time.Duration(retentionDays) * 24 * time.Hour,
	}, true
}

func resolvePersistenceBaseDir(cfg *config.Config, configPath string) string {
	if cfg == nil {
		return ""
	}
	dir := strings.TrimSpace(cfg.UsagePersistenceDir)
	if dir == "" {
		if base := util.WritablePath(); base != "" {
			dir = base
		} else if configPath != "" {
			dir = filepath.Dir(configPath)
		} else if cfg.AuthDir != "" {
			dir = cfg.AuthDir
		} else {
			return ""
		}
	}
	if !filepath.IsAbs(dir) && configPath != "" {
		dir = filepath.Join(filepath.Dir(configPath), dir)
	}
	return filepath.Clean(dir)
}

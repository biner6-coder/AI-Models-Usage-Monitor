package core

import (
	"sync"
	"sync/atomic"
	"time"
)

type MonitorService struct {
	Config  *ConfigStore
	History *HistoryStore

	mu          sync.RWMutex
	snapshots   map[string]QuotaSnapshot
	lastUpdated time.Time
	subscribers []func()

	refreshing atomic.Bool
	pendingRef atomic.Bool
}

func NewMonitorService(sysLang string) *MonitorService {
	ms := &MonitorService{
		Config:    NewConfigStore(sysLang),
		History:   NewHistoryStore(),
		snapshots: make(map[string]QuotaSnapshot),
	}
	// Seed initial cached snapshots synchronously without blocking UI, then refresh in background
	ms.seedFastSnapshots()
	ms.RefreshAsync(false)
	return ms
}

func (ms *MonitorService) seedFastSnapshots() {
	cfg := ms.Config.Get()
	now := time.Now()
	initMap := make(map[string]QuotaSnapshot, len(cfg.Models))
	for _, m := range cfg.Models {
		snap := QuotaSnapshot{
			ModelID:     m.ID,
			Platform:    m.Platform,
			DisplayName: m.DisplayName,
			ShortLabel:  m.ShortLabel,
			UpdatedAt:   now,
		}
		if m.SourceMode == SourceModeManual {
			wReset := normalizeFutureReset(m.WeeklyResetUnix, 7*24*time.Hour, now)
			fReset := normalizeFutureReset(m.FiveHourResetUnix, 5*time.Hour, now)
			snap.Synced = true
			snap.WeeklyPct = clampPct(m.ManualWeeklyPct)
			snap.FiveHourPct = clampPct(m.ManualFiveHourPct)
			snap.WeeklyResetAt = wReset
			snap.FiveHourResetAt = fReset
			snap.WeeklyRemaining = wReset.Sub(now)
			snap.FiveHourRemaining = fReset.Sub(now)
			snap.WeeklyHasReset = true
			snap.FiveHourHasReset = true
			snap.ActiveSource = "calibrated"
		}
		initMap[m.ID] = snap
	}
	ms.mu.Lock()
	ms.snapshots = initMap
	ms.lastUpdated = now
	ms.mu.Unlock()
}

func (ms *MonitorService) OnChange(cb func()) {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	ms.subscribers = append(ms.subscribers, cb)
}

func (ms *MonitorService) NotifyChanged() {
	ms.mu.RLock()
	subs := make([]func(), len(ms.subscribers))
	copy(subs, ms.subscribers)
	ms.mu.RUnlock()
	for _, cb := range subs {
		cb()
	}
}

// RefreshAsync runs quota collection off the UI thread so clicking in Settings or polling never causes UI lag.
func (ms *MonitorService) RefreshAsync(forceHistory bool) {
	if !ms.refreshing.CompareAndSwap(false, true) {
		ms.pendingRef.Store(true)
		return
	}
	go func() {
		defer func() {
			ms.refreshing.Store(false)
			if ms.pendingRef.Swap(false) {
				ms.RefreshAsync(false)
			}
		}()
		ms.RefreshAll(forceHistory)
	}()
}

func (ms *MonitorService) RefreshAll(forceHistory bool) {
	cfg := ms.Config.Get()
	now := time.Now()
	nextMap := make(map[string]QuotaSnapshot, len(cfg.Models))

	for _, m := range cfg.Models {
		snap := FetchModelQuota(m, now)
		nextMap[m.ID] = snap
		if snap.Synced && (m.Enabled || forceHistory) {
			ms.History.RecordSnapshot(snap, forceHistory)
		}
	}

	ms.mu.Lock()
	ms.snapshots = nextMap
	ms.lastUpdated = now
	ms.mu.Unlock()

	ms.NotifyChanged()
}

func (ms *MonitorService) ActiveSnapshots() []QuotaSnapshot {
	enabled := ms.Config.EnabledModels()
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	out := make([]QuotaSnapshot, 0, len(enabled))
	for _, m := range enabled {
		if s, ok := ms.snapshots[m.ID]; ok {
			out = append(out, s)
		}
	}
	return out
}

func (ms *MonitorService) AllSnapshots() []QuotaSnapshot {
	cfg := ms.Config.Get()
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	out := make([]QuotaSnapshot, 0, len(cfg.Models))
	for _, m := range cfg.Models {
		if s, ok := ms.snapshots[m.ID]; ok {
			out = append(out, s)
		}
	}
	return out
}

func (ms *MonitorService) LastUpdated() time.Time {
	ms.mu.RLock()
	defer ms.mu.RUnlock()
	return ms.lastUpdated
}

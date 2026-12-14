package core

import (
	"sync"
	"time"
)

type MonitorService struct {
	Config  *ConfigStore
	History *HistoryStore

	mu          sync.RWMutex
	snapshots   map[string]QuotaSnapshot
	lastUpdated time.Time
	subscribers []func()
}

func NewMonitorService(sysLang string) *MonitorService {
	ms := &MonitorService{
		Config:    NewConfigStore(sysLang),
		History:   NewHistoryStore(),
		snapshots: make(map[string]QuotaSnapshot),
	}
	ms.RefreshAll(false)
	return ms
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

func (ms *MonitorService) RefreshAll(forceHistory bool) {
	cfg := ms.Config.Get()
	now := time.Now()
	nextMap := make(map[string]QuotaSnapshot, len(cfg.Models))

	for _, m := range cfg.Models {
		snap := FetchModelQuota(m, now)
		nextMap[m.ID] = snap
		// 未连接真实数据源的快照不写入历史统计，避免污染数据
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

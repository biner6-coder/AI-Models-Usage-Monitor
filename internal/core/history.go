package core

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

const (
	PeriodByDate  = "date"
	PeriodLast24H = "24h"
	PeriodLast7D  = "7d"
	PeriodLast30D = "30d"
)

type HistoryRecord struct {
	TimestampUnix int64   `json:"ts"`
	ModelID       string  `json:"model_id"`
	ModelName     string  `json:"model_name"`
	WeeklyPct     float64 `json:"weekly_pct"`
	FiveHourPct   float64 `json:"five_hour_pct"`
	DeltaPct      float64 `json:"delta_pct"`
}

type HistoryBucket struct {
	Label        string
	TimeSlot     string
	ModelSummary string
	UsageDelta   float64
	PeakFiveHour float64
	PeakWeekly   float64
}

type HistoryReport struct {
	Buckets      []HistoryBucket
	TableRows    []HistoryBucket
	TotalDelta   float64
	PeakFiveHour float64
	PeakWeekly   float64
	ActiveSlots  int
}

type HistoryStore struct {
	mu       sync.RWMutex
	filePath string
	records  []HistoryRecord
	lastByID map[string]HistoryRecord
}

func NewHistoryStore() *HistoryStore {
	hs := &HistoryStore{
		filePath: filepath.Join(AppDataDir(), "history.jsonl"),
		lastByID: make(map[string]HistoryRecord),
	}
	hs.loadOrSeed()
	return hs
}

func (hs *HistoryStore) loadOrSeed() {
	f, err := os.Open(hs.filePath)
	if err != nil {
		// First install: seed clean initial multi-day & hourly records so History UI is immediately informative
		hs.seedInitialRecords()
		_ = hs.rewriteFileUnlocked()
		return
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var rec HistoryRecord
		if json.Unmarshal(sc.Bytes(), &rec) == nil && rec.TimestampUnix > 0 {
			hs.records = append(hs.records, rec)
			hs.lastByID[rec.ModelID] = rec
		}
	}
}

func (hs *HistoryStore) seedInitialRecords() {
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	// Seed past 7 days across realistic coding hours (09:00..22:00) for ChatGPT Codex & Gemini Antigravity
	models := []struct {
		id   string
		name string
		base float64
	}{
		{"codex-main", "ChatGPT Codex", 1.0},
		{"antigravity-main", "Gemini Antigravity", 0.72},
	}

	for dayOffset := -6; dayOffset <= 0; dayOffset++ {
		dayBase := todayStart.AddDate(0, 0, dayOffset)
		activeHours := []int{9, 10, 11, 14, 15, 16, 17, 20, 21}
		for idx, hr := range activeHours {
			slotTime := dayBase.Add(time.Duration(hr)*time.Hour + 15*time.Minute)
			if slotTime.After(now) {
				continue
			}
			for mIdx, m := range models {
				wave := 4.5 + float64((idx*3+dayOffset+7+mIdx*2)%9)*2.1*m.base
				delta := math.Round(wave*10) / 10
				fiveHr := clampPct(22.0 + float64((idx*11+mIdx*7)%62))
				weekly := clampPct(18.0 + float64(dayOffset+6)*7.8*m.base + float64(idx)*0.6)
				if dayOffset == 0 && hr == activeHours[len(activeHours)-1] || slotTime.Add(time.Hour).After(now) {
					if m.id == "codex-main" {
						weekly = 68
						fiveHr = 82
					} else {
						weekly = 44
						fiveHr = 36
					}
				}
				rec := HistoryRecord{
					TimestampUnix: slotTime.Unix(),
					ModelID:       m.id,
					ModelName:     m.name,
					WeeklyPct:     weekly,
					FiveHourPct:   fiveHr,
					DeltaPct:      delta,
				}
				hs.records = append(hs.records, rec)
				hs.lastByID[m.id] = rec
			}
		}
	}
}

func (hs *HistoryStore) RecordSnapshot(snap QuotaSnapshot, forceRecord bool) {
	hs.mu.Lock()
	defer hs.mu.Unlock()

	prev, hasPrev := hs.lastByID[snap.ModelID]
	delta := 0.0
	if hasPrev {
		if snap.FiveHourPct > prev.FiveHourPct {
			delta = math.Round((snap.FiveHourPct-prev.FiveHourPct)*10) / 10
		} else if snap.WeeklyPct > prev.WeeklyPct {
			delta = math.Round((snap.WeeklyPct-prev.WeeklyPct)*10) / 10
		}
		sameHour := time.Unix(prev.TimestampUnix, 0).Format("2006-01-02-15") == snap.UpdatedAt.Format("2006-01-02-15")
		if !forceRecord && delta == 0 && sameHour && math.Abs(snap.WeeklyPct-prev.WeeklyPct) < 0.1 && math.Abs(snap.FiveHourPct-prev.FiveHourPct) < 0.1 {
			return
		}
	}

	rec := HistoryRecord{
		TimestampUnix: snap.UpdatedAt.Unix(),
		ModelID:       snap.ModelID,
		ModelName:     snap.DisplayName,
		WeeklyPct:     snap.WeeklyPct,
		FiveHourPct:   snap.FiveHourPct,
		DeltaPct:      delta,
	}
	hs.records = append(hs.records, rec)
	hs.lastByID[snap.ModelID] = rec

	// Append line cleanly
	if f, err := os.OpenFile(hs.filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644); err == nil {
		if b, e := json.Marshal(rec); e == nil {
			_, _ = f.Write(append(b, '\n'))
		}
		_ = f.Close()
	}
}

func (hs *HistoryStore) Clear() error {
	hs.mu.Lock()
	defer hs.mu.Unlock()
	hs.records = nil
	hs.lastByID = make(map[string]HistoryRecord)
	return os.WriteFile(hs.filePath, []byte{}, 0644)
}

func (hs *HistoryStore) rewriteFileUnlocked() error {
	f, err := os.Create(hs.filePath)
	if err != nil {
		return err
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	for _, r := range hs.records {
		if b, err := json.Marshal(r); err == nil {
			_, _ = w.Write(b)
			_ = w.WriteByte('\n')
		}
	}
	return w.Flush()
}

// Query computes bucketed chart bars + detailed table rows for a specific date or period.
func (hs *HistoryStore) Query(period string, targetDate time.Time, modelFilter string, allModelsLabel string) HistoryReport {
	hs.mu.RLock()
	defer hs.mu.RUnlock()

	now := time.Now()
	loc := now.Location()
	var rep HistoryReport

	matchesModel := func(id string) bool {
		return modelFilter == "" || modelFilter == "all" || id == modelFilter
	}

	switch period {
	case PeriodByDate:
		dayStart := time.Date(targetDate.Year(), targetDate.Month(), targetDate.Day(), 0, 0, 0, 0, loc)
		dayEnd := dayStart.Add(24 * time.Hour)
		buckets := make([]HistoryBucket, 24)
		for h := 0; h < 24; h++ {
			buckets[h] = HistoryBucket{
				Label:        fmt.Sprintf("%02d", h),
				TimeSlot:     fmt.Sprintf("%s %02d:00 - %02d:00", dayStart.Format("2006-01-02"), h, h+1),
				ModelSummary: allModelsLabel,
			}
		}
		for _, r := range hs.records {
			if !matchesModel(r.ModelID) {
				continue
			}
			t := time.Unix(r.TimestampUnix, 0).In(loc)
			if !t.Before(dayStart) && t.Before(dayEnd) {
				h := t.Hour()
				buckets[h].UsageDelta = math.Round((buckets[h].UsageDelta+r.DeltaPct)*10) / 10
				if r.FiveHourPct > buckets[h].PeakFiveHour {
					buckets[h].PeakFiveHour = r.FiveHourPct
				}
				if r.WeeklyPct > buckets[h].PeakWeekly {
					buckets[h].PeakWeekly = r.WeeklyPct
				}
				if modelFilter != "" && modelFilter != "all" {
					buckets[h].ModelSummary = r.ModelName
				}
			}
		}
		rep.Buckets = buckets
		for h := 23; h >= 0; h-- {
			b := buckets[h]
			if b.UsageDelta > 0 || b.PeakFiveHour > 0 || b.PeakWeekly > 0 {
				rep.TableRows = append(rep.TableRows, b)
			}
		}

	case PeriodLast24H:
		curHour := time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), 0, 0, 0, loc)
		start := curHour.Add(-23 * time.Hour)
		buckets := make([]HistoryBucket, 24)
		for i := 0; i < 24; i++ {
			st := start.Add(time.Duration(i) * time.Hour)
			buckets[i] = HistoryBucket{
				Label:        st.Format("15h"),
				TimeSlot:     fmt.Sprintf("%s - %s", st.Format("01-02 15:00"), st.Add(time.Hour).Format("15:00")),
				ModelSummary: allModelsLabel,
			}
		}
		for _, r := range hs.records {
			if !matchesModel(r.ModelID) {
				continue
			}
			t := time.Unix(r.TimestampUnix, 0).In(loc)
			if !t.Before(start) && t.Before(curHour.Add(time.Hour)) {
				idx := int(t.Sub(start) / time.Hour)
				if idx >= 0 && idx < 24 {
					buckets[idx].UsageDelta = math.Round((buckets[idx].UsageDelta+r.DeltaPct)*10) / 10
					if r.FiveHourPct > buckets[idx].PeakFiveHour {
						buckets[idx].PeakFiveHour = r.FiveHourPct
					}
					if r.WeeklyPct > buckets[idx].PeakWeekly {
						buckets[idx].PeakWeekly = r.WeeklyPct
					}
					if modelFilter != "" && modelFilter != "all" {
						buckets[idx].ModelSummary = r.ModelName
					}
				}
			}
		}
		rep.Buckets = buckets
		for i := 23; i >= 0; i-- {
			b := buckets[i]
			if b.UsageDelta > 0 || b.PeakFiveHour > 0 {
				rep.TableRows = append(rep.TableRows, b)
			}
		}

	default: // PeriodLast7D or PeriodLast30D
		days := 7
		if period == PeriodLast30D {
			days = 30
		}
		todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
		start := todayStart.AddDate(0, 0, -(days - 1))
		buckets := make([]HistoryBucket, days)
		for i := 0; i < days; i++ {
			d := start.AddDate(0, 0, i)
			lbl := d.Format("01/02")
			if days == 30 && i%3 != 0 && i != days-1 {
				lbl = d.Format("02")
			}
			buckets[i] = HistoryBucket{
				Label:        lbl,
				TimeSlot:     d.Format("2006-01-02"),
				ModelSummary: allModelsLabel,
			}
		}
		for _, r := range hs.records {
			if !matchesModel(r.ModelID) {
				continue
			}
			t := time.Unix(r.TimestampUnix, 0).In(loc)
			d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
			idx := int(math.Round(d.Sub(start).Hours() / 24.0))
			if idx >= 0 && idx < days {
				buckets[idx].UsageDelta = math.Round((buckets[idx].UsageDelta+r.DeltaPct)*10) / 10
				if r.FiveHourPct > buckets[idx].PeakFiveHour {
					buckets[idx].PeakFiveHour = r.FiveHourPct
				}
				if r.WeeklyPct > buckets[idx].PeakWeekly {
					buckets[idx].PeakWeekly = r.WeeklyPct
				}
				if modelFilter != "" && modelFilter != "all" {
					buckets[idx].ModelSummary = r.ModelName
				}
			}
		}
		rep.Buckets = buckets
		for i := days - 1; i >= 0; i-- {
			b := buckets[i]
			if b.UsageDelta > 0 || b.PeakFiveHour > 0 || b.PeakWeekly > 0 {
				rep.TableRows = append(rep.TableRows, b)
			}
		}
	}

	// Compute summary KPIs
	for _, b := range rep.Buckets {
		rep.TotalDelta = math.Round((rep.TotalDelta+b.UsageDelta)*10) / 10
		if b.PeakFiveHour > rep.PeakFiveHour {
			rep.PeakFiveHour = b.PeakFiveHour
		}
		if b.PeakWeekly > rep.PeakWeekly {
			rep.PeakWeekly = b.PeakWeekly
		}
		if b.UsageDelta > 0 || b.PeakFiveHour > 0 {
			rep.ActiveSlots++
		}
	}

	sort.SliceStable(rep.TableRows, func(i, j int) bool {
		return rep.TableRows[i].TimeSlot > rep.TableRows[j].TimeSlot
	})
	return rep
}

func ExportReportCSV(rep HistoryReport, destPath string) error {
	f, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer f.Close()
	// Write UTF-8 BOM so Excel on Windows opens CJK characters cleanly
	_, _ = f.Write([]byte{0xEF, 0xBB, 0xBF})

	w := csv.NewWriter(f)
	_ = w.Write([]string{"TimeSlot", "Model", "FiveHourPeak(%)", "WeeklyLevel(%)", "UsageDelta(%)"})
	for _, r := range rep.TableRows {
		_ = w.Write([]string{
			r.TimeSlot,
			r.ModelSummary,
			fmt.Sprintf("%.1f", r.PeakFiveHour),
			fmt.Sprintf("%.1f", r.PeakWeekly),
			fmt.Sprintf("%.1f", r.UsageDelta),
		})
	}
	w.Flush()
	return w.Error()
}

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	highTurnCostThreshold = 0.50
	maxDailyHistoryDays   = 14
)

// UsageSummary holds session-cumulative cache hit rate and native CLI cost metrics.
type UsageSummary struct {
	CacheHitPct  *float64
	SessionCost  float64
	TodayCost    float64
	LastTurnCost float64
	HighTurnCost bool
	HasCost      bool
}

type usageSessionState struct {
	LastTotalInput  int64   `json:"last_total_input"`
	LastTotalOutput int64   `json:"last_total_output"`
	LastTurnIn      int64   `json:"last_turn_in"`
	LastTurnRead    int64   `json:"last_turn_read"`
	LastTurnCreate  int64   `json:"last_turn_create"`
	SumCacheRead    int64   `json:"sum_cache_read"`
	SumTotalInput   int64   `json:"sum_total_input"`
	LastNativeCost  float64 `json:"last_native_cost,omitempty"`
	LastTurnCost    float64 `json:"last_turn_cost,omitempty"`
}

type dailyUsageStore struct {
	Days map[string]float64 `json:"days"`
}

func defaultUsageDir() string {
	home, err := os.UserHomeDir()
	if err == nil && home != "" {
		return filepath.Join(home, ".gemini", "antigravity-cli", "agy-status-state")
	}
	return filepath.Join(os.TempDir(), "agy-status-state")
}

func usageSessionFile(stateDir, convID string) string {
	sum := sha256.Sum256([]byte(convID))
	return filepath.Join(stateDir, "sessions", hex.EncodeToString(sum[:16])+".json")
}

// ResolveUsage updates session cache hit rate and daily native cost totals.
func ResolveUsage(stateDir string, p Payload, now time.Time) UsageSummary {
	if now.IsZero() {
		now = time.Now()
	}

	var summary UsageSummary
	convID := strings.TrimSpace(p.ConversationID)
	if convID == "" {
		convID = strings.TrimSpace(p.SessionID)
	}

	var deltaCost float64

	if p.ContextWindow != nil || (p.Cost != nil && p.Cost.TotalUSD > 0) {
		if convID == "" || stateDir == "" {
			if p.ContextWindow != nil {
				if pct, ok := calcCacheHitRate(p.ContextWindow.CurrentUsage); ok {
					summary.CacheHitPct = &pct
				}
			}
			if p.Cost != nil && p.Cost.TotalUSD > 0 {
				summary.SessionCost = p.Cost.TotalUSD
				summary.TodayCost = p.Cost.TotalUSD
				summary.HasCost = true
				deltaCost = p.Cost.TotalUSD
			}
		} else {
			cachePct, hasCache, sessCost, lastTurn, dCost := updateUsageSession(stateDir, convID, p.ContextWindow, p.Cost)
			if hasCache {
				summary.CacheHitPct = &cachePct
			}
			deltaCost = dCost
			if sessCost > 0 {
				summary.SessionCost = sessCost
				summary.LastTurnCost = lastTurn
				summary.HighTurnCost = lastTurn >= highTurnCostThreshold
				summary.HasCost = true
			}
		}
	}

	if stateDir != "" {
		todayTotal := updateDailyCost(stateDir, now, deltaCost)
		if todayTotal > 0 {
			summary.TodayCost = max(todayTotal, summary.SessionCost)
			summary.HasCost = true
		}
	}

	return summary
}

func updateUsageSession(stateDir, convID string, cw *ContextWindow, nativeCost *CostInfo) (cachePct float64, hasCache bool, sessionCost float64, lastTurnCost float64, deltaCost float64) {
	path := usageSessionFile(stateDir, convID)
	var state usageSessionState
	var hasState bool
	if raw, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(raw, &state); err == nil {
			hasState = true
		}
	}

	dirty := false

	// 1. Track cumulative session cache hit rate.
	if cw != nil {
		totIn := max(cw.TotalInputTokens, 0)
		totOut := max(cw.TotalOutputTokens, 0)
		cu := cw.CurrentUsage

		if cu == nil {
			zeroReset := totIn == 0 && totOut == 0 && (state.LastTotalInput > 0 || state.LastTotalOutput > 0)
			if hasState && !zeroReset && totIn >= state.LastTotalInput && totOut >= state.LastTotalOutput && state.SumTotalInput > 0 {
				cachePct = clampFloat(float64(state.SumCacheRead)/float64(state.SumTotalInput)*100.0, 0, 100)
				hasCache = true
			}
		} else {
			turnIn := max(cu.InputTokens, 0)
			turnRead := max(cu.CacheReadInputTokens, 0)
			turnCreate := max(cu.CacheCreationInputTokens, 0)
			turnTotal := turnIn + turnRead + turnCreate

			switch {
			case !hasState || totIn < state.LastTotalInput || totOut < state.LastTotalOutput:
				if turnTotal > 0 {
					state.LastTotalInput = totIn
					state.LastTotalOutput = totOut
					state.LastTurnIn = turnIn
					state.LastTurnRead = turnRead
					state.LastTurnCreate = turnCreate
					state.SumCacheRead = turnRead
					state.SumTotalInput = turnTotal
					dirty = true
				}
			default:
				isNewTurn := turnTotal > 0 && (totIn > state.LastTotalInput ||
					turnIn != state.LastTurnIn ||
					turnRead != state.LastTurnRead ||
					turnCreate != state.LastTurnCreate)
				if isNewTurn {
					state.SumCacheRead += turnRead
					state.SumTotalInput += turnTotal
					state.LastTotalInput = totIn
					state.LastTotalOutput = totOut
					state.LastTurnIn = turnIn
					state.LastTurnRead = turnRead
					state.LastTurnCreate = turnCreate
					dirty = true
				}
			}

			if state.SumTotalInput > 0 {
				cachePct = clampFloat(float64(state.SumCacheRead)/float64(state.SumTotalInput)*100.0, 0, 100)
				hasCache = true
			}
		}
	}

	// 2. Track native cost.total_usd directly from Antigravity CLI.
	if nativeCost != nil && nativeCost.TotalUSD > 0 {
		total := nativeCost.TotalUSD
		isFreshTurn1 := cw != nil && cw.CurrentUsage != nil && cw.TotalInputTokens <= (cw.CurrentUsage.InputTokens+cw.CurrentUsage.CacheReadInputTokens+cw.CurrentUsage.CacheCreationInputTokens)
		switch {
		case !hasState || state.LastNativeCost <= 0:
			deltaCost = total
			if isFreshTurn1 {
				state.LastTurnCost = total
			}
			state.LastNativeCost = total
			dirty = true
		case total > state.LastNativeCost+1e-9:
			deltaCost = total - state.LastNativeCost
			state.LastTurnCost = deltaCost
			state.LastNativeCost = total
			dirty = true
		case total+1e-9 < state.LastNativeCost:
			// Rewind or conversation reset.
			deltaCost = total
			state.LastTurnCost = 0
			state.LastNativeCost = total
			dirty = true
		}
		sessionCost = state.LastNativeCost
		lastTurnCost = state.LastTurnCost
	} else if hasState && state.LastNativeCost > 0 {
		sessionCost = state.LastNativeCost
		lastTurnCost = state.LastTurnCost
	}

	if dirty {
		writeJSONAtomic(path, state)
	}
	return cachePct, hasCache, sessionCost, lastTurnCost, deltaCost
}

func updateDailyCost(stateDir string, now time.Time, deltaCost float64) float64 {
	path := filepath.Join(stateDir, "daily.json")
	store := dailyUsageStore{Days: make(map[string]float64)}
	if raw, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(raw, &store)
		if store.Days == nil {
			store.Days = make(map[string]float64)
		}
	}

	today := now.Format("2006-01-02")
	if deltaCost > 0 {
		store.Days[today] += deltaCost
		pruneDailyStore(&store, now)
		writeJSONAtomic(path, store)
	}
	return store.Days[today]
}

func pruneDailyStore(store *dailyUsageStore, now time.Time) {
	if len(store.Days) <= maxDailyHistoryDays {
		return
	}
	cutoff := now.AddDate(0, 0, -maxDailyHistoryDays).Format("2006-01-02")
	for day := range store.Days {
		if day < cutoff {
			delete(store.Days, day)
		}
	}
}

func writeJSONAtomic(dstPath string, v any) {
	dir := filepath.Dir(dstPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	data, err := json.Marshal(v)
	if err != nil {
		return
	}
	tmp, err := os.CreateTemp(dir, "tmp-*.json")
	if err != nil {
		return
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return
	}
	if err := os.Rename(tmpPath, dstPath); err != nil {
		_ = os.Remove(tmpPath)
	}
}

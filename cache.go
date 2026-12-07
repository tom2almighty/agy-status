package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

type sessionCacheState struct {
	LastTotalInput  int64 `json:"last_total_input"`
	LastTotalOutput int64 `json:"last_total_output"`
	LastTurnIn      int64 `json:"last_turn_in"`
	LastTurnRead    int64 `json:"last_turn_read"`
	LastTurnCreate  int64 `json:"last_turn_create"`
	SumCacheRead    int64 `json:"sum_cache_read"`
	SumTotalInput   int64 `json:"sum_total_input"`
}

func defaultCacheDir() string {
	return filepath.Join(os.TempDir(), "agy-status-cache")
}

func sessionCacheFile(cacheDir, convID string) string {
	sum := sha256.Sum256([]byte(convID))
	return filepath.Join(cacheDir, hex.EncodeToString(sum[:16])+".json")
}

// ResolveSessionCache tracks and returns cumulative cache hit percentage per conversation.
func ResolveSessionCache(cacheDir string, p Payload) (float64, bool) {
	if p.ContextWindow == nil {
		return 0, false
	}

	convID := strings.TrimSpace(p.ConversationID)
	if convID == "" {
		convID = strings.TrimSpace(p.SessionID)
	}
	if convID == "" || cacheDir == "" {
		return calcCacheHitRate(p.ContextWindow.CurrentUsage)
	}

	path := sessionCacheFile(cacheDir, convID)
	var state sessionCacheState
	var hasState bool
	if raw, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(raw, &state); err == nil {
			hasState = true
		}
	}

	totIn := max(p.ContextWindow.TotalInputTokens, 0)
	totOut := max(p.ContextWindow.TotalOutputTokens, 0)

	cu := p.ContextWindow.CurrentUsage
	if cu == nil {
		zeroReset := totIn == 0 && totOut == 0 && (state.LastTotalInput > 0 || state.LastTotalOutput > 0)
		if hasState && !zeroReset && totIn >= state.LastTotalInput && totOut >= state.LastTotalOutput && state.SumTotalInput > 0 {
			return clampFloat(float64(state.SumCacheRead)/float64(state.SumTotalInput)*100.0, 0, 100), true
		}
		return 0, false
	}

	turnIn := max(cu.InputTokens, 0)
	turnRead := max(cu.CacheReadInputTokens, 0)
	turnCreate := max(cu.CacheCreationInputTokens, 0)
	turnTotal := turnIn + turnRead + turnCreate

	switch {
	case !hasState:
		if turnTotal <= 0 {
			return 0, false
		}
		state = sessionCacheState{
			LastTotalInput:  totIn,
			LastTotalOutput: totOut,
			LastTurnIn:      turnIn,
			LastTurnRead:    turnRead,
			LastTurnCreate:  turnCreate,
			SumCacheRead:    turnRead,
			SumTotalInput:   turnTotal,
		}
		writeSessionCache(cacheDir, path, state)
		return clampFloat(float64(state.SumCacheRead)/float64(state.SumTotalInput)*100.0, 0, 100), true

	case totIn < state.LastTotalInput || totOut < state.LastTotalOutput:
		state = sessionCacheState{
			LastTotalInput:  totIn,
			LastTotalOutput: totOut,
			LastTurnIn:      turnIn,
			LastTurnRead:    turnRead,
			LastTurnCreate:  turnCreate,
			SumCacheRead:    turnRead,
			SumTotalInput:   turnTotal,
		}
		writeSessionCache(cacheDir, path, state)
		if state.SumTotalInput <= 0 {
			return 0, false
		}
		return clampFloat(float64(state.SumCacheRead)/float64(state.SumTotalInput)*100.0, 0, 100), true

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
			writeSessionCache(cacheDir, path, state)
		}
		if state.SumTotalInput <= 0 {
			return 0, false
		}
		return clampFloat(float64(state.SumCacheRead)/float64(state.SumTotalInput)*100.0, 0, 100), true
	}
}

func writeSessionCache(cacheDir, dstPath string, state sessionCacheState) {
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return
	}
	data, err := json.Marshal(state)
	if err != nil {
		return
	}
	tmp, err := os.CreateTemp(cacheDir, "tmp-*.json")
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

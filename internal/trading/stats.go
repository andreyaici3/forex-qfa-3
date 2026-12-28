package trading

func (s *Service) RuntimeStats() map[string]any {
	out := map[string]any{
		"worker_id":             "execution-sync",
		"sync_interval_sec":     10,
		"active_commands":       s.activeSyncs.Load(),
		"processed_commands":    s.processedOps.Load(),
		"failed_commands":       s.failedOps.Load(),
		"active_syncs":          s.activeSyncs.Load(),
		"tracked_account_locks": 0,
	}
	locks := 0
	s.locks.Range(func(_, _ any) bool {
		locks++
		return true
	})
	out["tracked_account_locks"] = locks

	s.statsMu.Lock()
	defer s.statsMu.Unlock()
	if !s.lastSyncAt.IsZero() {
		out["last_sync_at"] = s.lastSyncAt
		out["last_sync_duration_ms"] = float64(s.lastSyncDur.Milliseconds())
		out["last_sync_accounts"] = 0
		out["last_sync_updated"] = s.lastSynced
		out["last_sync_failed"] = s.lastFailed
		if s.lastSyncErr != "" {
			out["last_sync_error"] = s.lastSyncErr
		}
	}
	return out
}

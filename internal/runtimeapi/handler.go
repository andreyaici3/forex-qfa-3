package runtimeapi

import (
	"bufio"
	"context"
	"net/http"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/andreyaici3/forex-qfa-3/internal/http/response"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type statsProvider interface {
	RuntimeStats() map[string]any
}

type Handler struct {
	db        *pgxpool.Pool
	stats     statsProvider
	startedAt time.Time
}

func NewHandler(db *pgxpool.Pool, stats statsProvider) *Handler {
	return &Handler{db: db, stats: stats, startedAt: time.Now()}
}

// Runtime godoc
// @Summary Runtime statistics (admin)
// @Description Process memory, Go runtime, goroutine groups, PostgreSQL pool and execution worker statistics.
// @Tags Runtime
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Envelope
// @Router /api/v1/admin/runtime [get]
func (h *Handler) Runtime(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 4*time.Second)
	defer cancel()
	mem, proc := memorySnapshot()
	data := map[string]any{
		"generated_at": time.Now().UTC(),
		"runtime":      runtimeSnapshot(h.startedAt, proc),
		"memory":       mem,
		"goroutines":   collectGoroutineSnapshot(),
		"datastores":   h.datastoreSnapshot(),
		"jobs":         h.jobsSnapshot(ctx),
	}
	response.Success(c, http.StatusOK, "runtime statistics retrieved successfully", data)
}

type processStat struct {
	RSSBytes     int64
	VMSBytes     int64
	PeakRSSBytes int64
	Threads      int
	OpenFDs      int
}

func runtimeSnapshot(startedAt time.Time, proc processStat) map[string]any {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	var lastGC any
	if ms.LastGC != 0 {
		lastGC = time.Unix(0, int64(ms.LastGC)).UTC()
	}
	return map[string]any{
		"go_version":        runtime.Version(),
		"os":                runtime.GOOS,
		"arch":              runtime.GOARCH,
		"num_cpu":           runtime.NumCPU(),
		"gomaxprocs":        runtime.GOMAXPROCS(0),
		"started_at":        startedAt.UTC(),
		"uptime_seconds":    time.Since(startedAt).Seconds(),
		"goroutines":        runtime.NumGoroutine(),
		"threads":           proc.Threads,
		"open_fds":          proc.OpenFDs,
		"gc_count":          ms.NumGC,
		"gc_pause_total_ms": float64(ms.PauseTotalNs) / 1e6,
		"last_gc":           lastGC,
	}
}

func memorySnapshot() (map[string]any, processStat) {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	ps := processSnapshot()
	mem := map[string]any{
		"process_rss_bytes":       ps.RSSBytes,
		"process_vms_bytes":       ps.VMSBytes,
		"process_peak_rss_bytes":  ps.PeakRSSBytes,
		"go_heap_alloc_bytes":     ms.HeapAlloc,
		"go_heap_sys_bytes":       ms.HeapSys,
		"go_heap_inuse_bytes":     ms.HeapInuse,
		"go_heap_idle_bytes":      ms.HeapIdle,
		"go_heap_released_bytes":  ms.HeapReleased,
		"go_heap_objects":         ms.HeapObjects,
		"go_stack_inuse_bytes":    ms.StackInuse,
		"go_stack_sys_bytes":      ms.StackSys,
		"go_ms_span_inuse_bytes":  ms.MSpanInuse,
		"go_ms_cache_inuse_bytes": ms.MCacheInuse,
		"go_other_sys_bytes":      ms.OtherSys,
		"go_gc_sys_bytes":         ms.GCSys,
		"go_sys_bytes":            ms.Sys,
		"go_total_alloc_bytes":    ms.TotalAlloc,
	}
	return mem, ps
}

func processSnapshot() processStat {
	var ps processStat
	if f, err := os.Open("/proc/self/status"); err == nil {
		defer f.Close()
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			fields := strings.Fields(sc.Text())
			if len(fields) < 2 {
				continue
			}
			switch fields[0] {
			case "VmRSS:":
				ps.RSSBytes = parseKB(fields[1])
			case "VmSize:":
				ps.VMSBytes = parseKB(fields[1])
			case "VmHWM:":
				ps.PeakRSSBytes = parseKB(fields[1])
			case "Threads:":
				ps.Threads, _ = strconv.Atoi(fields[1])
			}
		}
	}
	if entries, err := os.ReadDir("/proc/self/fd"); err == nil {
		ps.OpenFDs = len(entries)
	}
	return ps
}

func parseKB(s string) int64 {
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0
	}
	return v * 1024
}

type goroutineStateCount struct {
	State string `json:"state"`
	Count int    `json:"count"`
}

type goroutineGroup struct {
	State    string   `json:"state"`
	Function string   `json:"function"`
	Count    int      `json:"count"`
	Sample   []string `json:"sample"`
}

type goroutineInfo struct {
	Total   int                   `json:"total"`
	ByState []goroutineStateCount `json:"by_state"`
	Groups  []goroutineGroup      `json:"groups"`
}

func collectGoroutineSnapshot() goroutineInfo {
	var buf []byte
	for size := 1 << 20; ; size *= 2 {
		buf = make([]byte, size)
		n := runtime.Stack(buf, true)
		if n < len(buf) || size >= 16<<20 {
			buf = buf[:n]
			break
		}
	}
	groups, states, total := parseGoroutineDump(string(buf))
	return goroutineInfo{Total: total, ByState: states, Groups: groups}
}

func parseGoroutineDump(dump string) ([]goroutineGroup, []goroutineStateCount, int) {
	const maxGroups = 150
	groupMap := make(map[string]*goroutineGroup)
	stateMap := make(map[string]int)
	total := 0
	for _, block := range strings.Split(strings.TrimSpace(dump), "\n\n") {
		lines := strings.Split(block, "\n")
		if len(lines) == 0 || !strings.HasPrefix(lines[0], "goroutine ") {
			continue
		}
		total++
		state := parseGoroutineState(lines[0])
		if state == "" {
			state = "unknown"
		}
		stateMap[state]++
		var funcs []string
		createdBy := ""
		for _, line := range lines[1:] {
			if line == "" || line[0] == '\t' || line[0] == ' ' {
				continue
			}
			if strings.HasPrefix(line, "created by ") {
				createdBy = strings.TrimPrefix(line, "created by ")
				if idx := strings.Index(createdBy, " in goroutine "); idx >= 0 {
					createdBy = createdBy[:idx]
				}
				continue
			}
			if fn := stripFrameArgs(strings.TrimSpace(line)); fn != "" {
				funcs = append(funcs, fn)
			}
		}
		primary := ""
		for _, fn := range funcs {
			if !skipGoroutineFrame(fn) {
				primary = fn
				break
			}
		}
		if primary == "" && len(funcs) > 0 {
			primary = funcs[0]
		}
		if primary == "" {
			primary = createdBy
		}
		if primary == "" {
			primary = "unknown"
		}
		sample := make([]string, 0, 7)
		for i, fn := range funcs {
			if i >= 6 {
				break
			}
			sample = append(sample, fn)
		}
		if createdBy != "" {
			sample = append(sample, "created by "+createdBy)
		}
		key := state + "|" + primary
		g, ok := groupMap[key]
		if !ok {
			g = &goroutineGroup{State: state, Function: primary, Sample: sample}
			groupMap[key] = g
		}
		g.Count++
	}
	states := make([]goroutineStateCount, 0, len(stateMap))
	for st, n := range stateMap {
		states = append(states, goroutineStateCount{State: st, Count: n})
	}
	sort.Slice(states, func(i, j int) bool {
		if states[i].Count != states[j].Count {
			return states[i].Count > states[j].Count
		}
		return states[i].State < states[j].State
	})
	groups := make([]goroutineGroup, 0, len(groupMap))
	for _, g := range groupMap {
		groups = append(groups, *g)
	}
	sort.Slice(groups, func(i, j int) bool {
		if groups[i].Count != groups[j].Count {
			return groups[i].Count > groups[j].Count
		}
		if groups[i].Function != groups[j].Function {
			return groups[i].Function < groups[j].Function
		}
		return groups[i].State < groups[j].State
	})
	if len(groups) > maxGroups {
		groups = groups[:maxGroups]
	}
	return groups, states, total
}

func parseGoroutineState(header string) string {
	start := strings.Index(header, "[")
	end := strings.Index(header, "]")
	if start < 0 || end <= start {
		return ""
	}
	raw := header[start+1 : end]
	if idx := strings.Index(raw, ","); idx >= 0 {
		raw = raw[:idx]
	}
	return strings.TrimSpace(raw)
}

func stripFrameArgs(line string) string {
	if idx := strings.LastIndex(line, "("); idx > 0 && strings.HasSuffix(line, ")") {
		return strings.TrimSpace(line[:idx])
	}
	return strings.TrimSpace(line)
}

func skipGoroutineFrame(fn string) bool {
	for _, prefix := range []string{"runtime.", "internal/poll.", "internal/runtime/", "internal/abi.", "sync.", "syscall.", "time."} {
		if strings.HasPrefix(fn, prefix) {
			return true
		}
	}
	return false
}

func (h *Handler) datastoreSnapshot() map[string]any {
	out := map[string]any{"sse_subscribers": 0}
	if h.db != nil {
		st := h.db.Stat()
		out["postgres"] = map[string]any{
			"max_conns":                  st.MaxConns(),
			"total_conns":                st.TotalConns(),
			"acquired_conns":             st.AcquiredConns(),
			"idle_conns":                 st.IdleConns(),
			"constructing_conns":         st.ConstructingConns(),
			"acquire_count":              st.AcquireCount(),
			"acquire_ms":                 float64(st.AcquireDuration().Microseconds()) / 1000.0,
			"empty_acquire_count":        st.EmptyAcquireCount(),
			"empty_acquire_wait_ms":      float64(st.EmptyAcquireWaitTime().Microseconds()) / 1000.0,
			"canceled_acquire_count":     st.CanceledAcquireCount(),
			"new_conns_count":            st.NewConnsCount(),
			"max_idle_destroy_count":     st.MaxIdleDestroyCount(),
			"max_lifetime_destroy_count": st.MaxLifetimeDestroyCount(),
		}
	}
	return out
}

type executionBrief struct {
	ID           string    `json:"id"`
	SignalID     string    `json:"signal_id"`
	SignalCode   string    `json:"signal_code"`
	Symbol       string    `json:"symbol"`
	MT5AccountID string    `json:"mt5_account_id"`
	AccountLabel string    `json:"account_label"`
	UserEmail    string    `json:"user_email"`
	Action       string    `json:"action"`
	Attempts     int       `json:"attempts"`
	LastError    string    `json:"last_error,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type failedPositionBrief struct {
	PositionID   string    `json:"position_id"`
	SignalID     string    `json:"signal_id"`
	SignalCode   string    `json:"signal_code"`
	Symbol       string    `json:"symbol"`
	MT5AccountID string    `json:"mt5_account_id"`
	AccountLabel string    `json:"account_label"`
	UserEmail    string    `json:"user_email"`
	LastError    string    `json:"last_error"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (h *Handler) jobsSnapshot(ctx context.Context) map[string]any {
	return map[string]any{
		"queues": []any{},
		"bridge": h.bridgeSnapshot(ctx),
	}
}

func (h *Handler) bridgeSnapshot(ctx context.Context) map[string]any {
	counts := map[string]int64{"queued": 0, "sent": 0, "done": 0, "failed": 0}
	positions := map[string]int64{"pending": 0, "open": 0, "failed": 0}
	out := map[string]any{
		"counts":               counts,
		"in_progress":          []executionBrief{},
		"recent_failed":        []executionBrief{},
		"positions":            positions,
		"active_poll_accounts": int64(0),
		"failed_positions":     []failedPositionBrief{},
	}
	if h.stats != nil {
		out["worker"] = h.stats.RuntimeStats()
	}
	if h.db == nil {
		return out
	}
	errs := make([]string, 0, 4)
	if rows, err := h.db.Query(ctx, `SELECT status, COUNT(*) FROM signal_executions GROUP BY status`); err != nil {
		errs = append(errs, "status counts: "+err.Error())
	} else {
		for rows.Next() {
			var st string
			var n int64
			if rows.Scan(&st, &n) == nil {
				switch st {
				case "pending":
					counts["queued"] += n
					positions["pending"] += n
				case "open":
					counts["sent"] += n
					positions["open"] += n
				case "closed":
					counts["done"] += n
				case "failed":
					counts["failed"] += n
					positions["failed"] += n
				}
			}
		}
		rows.Close()
	}
	if list, err := h.queryExecutions(ctx, `WHERE e.status IN ('pending','open') ORDER BY e.created_at ASC LIMIT 20`); err != nil {
		errs = append(errs, "in-progress: "+err.Error())
	} else {
		out["in_progress"] = list
	}
	if list, err := h.queryExecutions(ctx, `WHERE e.status = 'failed' ORDER BY e.updated_at DESC LIMIT 20`); err != nil {
		errs = append(errs, "failed: "+err.Error())
	} else {
		out["recent_failed"] = list
		failed := make([]failedPositionBrief, 0, len(list))
		for _, e := range list {
			failed = append(failed, failedPositionBrief{
				PositionID: e.ID, SignalID: e.SignalID, SignalCode: e.SignalCode, Symbol: e.Symbol,
				MT5AccountID: e.MT5AccountID, AccountLabel: e.AccountLabel, UserEmail: e.UserEmail,
				LastError: e.LastError, UpdatedAt: e.UpdatedAt,
			})
		}
		out["failed_positions"] = failed
	}
	var pollAccounts int64
	if err := h.db.QueryRow(ctx, `
		SELECT COUNT(DISTINCT account_id) FROM signal_executions
		WHERE status IN ('pending','open') AND (ticket IS NOT NULL OR position_ticket IS NOT NULL)`).Scan(&pollAccounts); err != nil {
		errs = append(errs, "active poll accounts: "+err.Error())
	} else {
		out["active_poll_accounts"] = pollAccounts
	}
	if len(errs) > 0 {
		out["error"] = strings.Join(errs, "; ")
	}
	return out
}

func (h *Handler) queryExecutions(ctx context.Context, where string) ([]executionBrief, error) {
	rows, err := h.db.Query(ctx, `
		SELECT e.id::text, e.signal_id::text, COALESCE(s.symbol, e.symbol), e.symbol,
		       e.account_id::text, COALESCE(a.name, ''), COALESCE(u.email, ''),
		       COALESCE(NULLIF(e.order_type, ''), e.status), e.last_error, e.created_at, e.updated_at
		FROM signal_executions e
		JOIN signals s ON s.id = e.signal_id
		JOIN metatrader_accounts a ON a.id = e.account_id
		LEFT JOIN users u ON u.id = a.user_id
		`+where)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]executionBrief, 0)
	for rows.Next() {
		var e executionBrief
		var lastErr *string
		if err := rows.Scan(&e.ID, &e.SignalID, &e.SignalCode, &e.Symbol, &e.MT5AccountID, &e.AccountLabel, &e.UserEmail, &e.Action, &lastErr, &e.CreatedAt, &e.UpdatedAt); err != nil {
			return nil, err
		}
		if lastErr != nil {
			e.LastError = *lastErr
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

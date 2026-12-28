package audit

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"time"

	authMiddleware "github.com/andreyaici3/forex-qfa-3/internal/auth/middleware"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Entry struct {
	ActorType  string
	ActorID    string
	Action     string
	EntityType string
	EntityID   string
	Metadata   map[string]any
	IP         string
}

type Log struct {
	ID         uuid.UUID       `json:"id"`
	ActorType  string          `json:"actor_type"`
	ActorID    string          `json:"actor_id"`
	Action     string          `json:"action"`
	EntityType string          `json:"entity_type"`
	EntityID   string          `json:"entity_id"`
	Metadata   json.RawMessage `json:"metadata"`
	IP         string          `json:"ip"`
	CreatedAt  time.Time       `json:"created_at"`
}

type Filter struct {
	ActorType  string
	Action     string
	EntityType string
	Limit      int
}

type Recorder struct {
	db     *pgxpool.Pool
	logger *slog.Logger
	ch     chan Entry
}

func NewRecorder(db *pgxpool.Pool, logger *slog.Logger) *Recorder {
	if logger == nil {
		logger = slog.Default()
	}
	return &Recorder{db: db, logger: logger, ch: make(chan Entry, 2048)}
}

func (r *Recorder) Record(e Entry) {
	if r == nil || r.db == nil {
		return
	}
	select {
	case r.ch <- e:
	default:
		r.logger.Warn("audit queue full, entry dropped", "action", e.Action)
	}
}

func (r *Recorder) Start(ctx context.Context) {
	if r == nil || r.db == nil {
		return
	}
	for {
		select {
		case <-ctx.Done():
			return
		case e := <-r.ch:
			r.write(e)
		}
	}
}

func (r *Recorder) write(e Entry) {
	var meta any
	if len(e.Metadata) > 0 {
		raw, err := json.Marshal(e.Metadata)
		if err == nil {
			meta = string(raw)
		}
	}
	writeCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, err := r.db.Exec(writeCtx, `
		INSERT INTO audit_logs (actor_type, actor_id, action, entity_type, entity_id, metadata, ip)
		VALUES ($1,$2,$3,$4,$5,$6::jsonb,$7)`,
		defaultString(e.ActorType, "system"), e.ActorID, e.Action, e.EntityType, e.EntityID, meta, e.IP)
	if err != nil {
		r.logger.Warn("write audit log failed", "error", err, "action", e.Action)
	}
}

func defaultString(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}

func (r *Recorder) Query(ctx context.Context, f Filter) ([]Log, error) {
	if r == nil || r.db == nil {
		return []Log{}, nil
	}
	if f.Limit <= 0 {
		f.Limit = 100
	}
	if f.Limit > 500 {
		f.Limit = 500
	}
	query := `SELECT id, actor_type, actor_id, action, entity_type, entity_id, metadata, ip, created_at FROM audit_logs WHERE 1=1`
	args := make([]any, 0, 4)
	add := func(cond string, val any) {
		args = append(args, val)
		query += ` AND ` + strings.ReplaceAll(cond, "?", "$"+itoa(len(args)))
	}
	if v := strings.TrimSpace(f.ActorType); v != "" && v != "all" {
		add("actor_type = ?", v)
	}
	if v := strings.TrimSpace(f.Action); v != "" {
		add("LOWER(action) LIKE LOWER(?)", "%"+v+"%")
	}
	if v := strings.TrimSpace(f.EntityType); v != "" {
		add("LOWER(entity_type) LIKE LOWER(?)", "%"+v+"%")
	}
	args = append(args, f.Limit)
	query += ` ORDER BY created_at DESC LIMIT $` + itoa(len(args))
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Log, 0)
	for rows.Next() {
		var l Log
		var meta *string
		if err := rows.Scan(&l.ID, &l.ActorType, &l.ActorID, &l.Action, &l.EntityType, &l.EntityID, &meta, &l.IP, &l.CreatedAt); err != nil {
			return nil, err
		}
		if meta != nil && *meta != "" {
			l.Metadata = json.RawMessage(*meta)
		} else {
			l.Metadata = json.RawMessage("{}")
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

// Middleware records mutating API requests after authentication runs.
func Middleware(recorder *Recorder) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if recorder == nil {
			return
		}
		method := c.Request.Method
		if method == "GET" || method == "HEAD" || method == "OPTIONS" {
			return
		}
		path := c.Request.URL.Path
		if !strings.HasPrefix(path, "/api/") {
			return
		}
		actorType := "system"
		actorID := ""
		if identity, ok := authMiddleware.GetUserIdentity(c); ok {
			actorType = string(identity.Role)
			actorID = identity.UserID.String()
		}
		entityType, entityID := deriveEntity(path)
		if id := c.Param("id"); id != "" {
			entityID = id
		}
		meta := map[string]any{
			"method":     method,
			"path":       path,
			"status":     c.Writer.Status(),
			"request_id": c.Writer.Header().Get("X-Request-ID"),
		}
		recorder.Record(Entry{
			ActorType:  actorType,
			ActorID:    actorID,
			Action:     method + " " + path,
			EntityType: entityType,
			EntityID:   entityID,
			Metadata:   meta,
			IP:         c.ClientIP(),
		})
	}
}

func deriveEntity(path string) (string, string) {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 3 {
		return "", ""
	}
	for _, p := range parts[2:] {
		if p == "me" || p == "admin" || p == "v1" {
			continue
		}
		return p, ""
	}
	return "", ""
}

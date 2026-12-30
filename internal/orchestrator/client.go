// Package orchestrator adalah client HTTP untuk MT5 Orchestrator (FastAPI)
// yang memasang MT5 + bridge di Windows VPS lewat agent PowerShell.
package orchestrator

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// APIError adalah error dari orchestrator (non-2xx) tanpa menyertakan API key.
type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("orchestrator HTTP %d: %s", e.Status, e.Message)
}

type Client struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

func NewClient(baseURL, apiKey string, timeout time.Duration) *Client {
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	return &Client{
		baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		apiKey:  strings.TrimSpace(apiKey),
		http:    &http.Client{Timeout: timeout},
	}
}

func (c *Client) Configured() bool {
	return c != nil && c.baseURL != "" && c.apiKey != ""
}

func (c *Client) BaseURL() string {
	if c == nil {
		return ""
	}
	return c.baseURL
}

type VPS struct {
	ID          string  `json:"id"`
	Name        string  `json:"name,omitempty"`
	IPAddress   *string `json:"ip_address,omitempty"`
	LastIP      *string `json:"last_ip,omitempty"`
	TokenPrefix string  `json:"token_prefix"`
	CreatedAt   string  `json:"created_at"`
	LastSeenAt  *string `json:"last_seen_at,omitempty"`
}

type VPSCreateResponse struct {
	VPSID      string  `json:"vps_id"`
	Name       string  `json:"name,omitempty"`
	IPAddress  *string `json:"ip_address,omitempty"`
	AgentToken string  `json:"agent_token"`
	CreatedAt  string  `json:"created_at"`
}

// InstallListItem adalah item dari GET /api/v1/installs (job install / MT5
// terpasang). Password dan API key tidak pernah dikembalikan orkestrator.
type InstallListItem struct {
	JobID           string         `json:"job_id"`
	VPSID           string         `json:"vps_id"`
	VPSName         *string        `json:"vps_name,omitempty"`
	VPSIPAddress    *string        `json:"vps_ip_address,omitempty"`
	VPSLastIP       *string        `json:"vps_last_ip,omitempty"`
	Kind            string         `json:"kind"`
	Status          string         `json:"status"`
	InstallDir      *string        `json:"install_dir,omitempty"`
	BridgeHost      *string        `json:"bridge_host,omitempty"`
	BridgePort      *int           `json:"bridge_port,omitempty"`
	BridgeMode      *string        `json:"bridge_mode,omitempty"`
	MT5TargetDir    *string        `json:"mt5_target_dir,omitempty"`
	MT5TerminalPath *string        `json:"mt5_terminal_path,omitempty"`
	MT5Login        *int64         `json:"mt5_login,omitempty"`
	MT5Server       *string        `json:"mt5_server,omitempty"`
	CreatedAt       *string        `json:"created_at,omitempty"`
	ClaimedAt       *string        `json:"claimed_at,omitempty"`
	UpdatedAt       *string        `json:"updated_at,omitempty"`
	FinishedAt      *string        `json:"finished_at,omitempty"`
	RemovedAt       *string        `json:"removed_at,omitempty"`
	Result          map[string]any `json:"result,omitempty"`
	Error           *string        `json:"error,omitempty"`
	// Diisi handler dari job remove_bridge terkait.
	SourceJobID *string      `json:"source_job_id,omitempty"`
	AccountDir  *string      `json:"account_dir,omitempty"`
	Removal     *RemovalInfo `json:"removal,omitempty"`
}

// RemovalInfo merangkum progres job remove_bridge untuk monitoring per install.
type RemovalInfo struct {
	JobID      string  `json:"job_id"`
	Status     string  `json:"status"`
	Step       string  `json:"step,omitempty"`
	Progress   *int    `json:"progress,omitempty"`
	Message    string  `json:"message,omitempty"`
	Level      string  `json:"level,omitempty"`
	Error      string  `json:"error,omitempty"`
	UpdatedAt  *string `json:"updated_at,omitempty"`
	FinishedAt *string `json:"finished_at,omitempty"`
}

type NotifyConfig struct {
	Enabled        *bool  `json:"enabled,omitempty"`
	WebhookURL     string `json:"webhook_url,omitempty"`
	WebhookSecret  string `json:"webhook_secret,omitempty"`
	TelegramToken  string `json:"telegram_token,omitempty"`
	TelegramChatID string `json:"telegram_chat_id,omitempty"`
}

type BridgeConfig struct {
	Host     string            `json:"host,omitempty"`
	Port     int               `json:"port,omitempty"`
	Mode     string            `json:"mode,omitempty"`
	APIKey   string            `json:"api_key,omitempty"`
	Notify   *NotifyConfig     `json:"notify,omitempty"`
	ExtraEnv map[string]string `json:"extra_env,omitempty"`
}

type MT5Config struct {
	TargetDir    string `json:"target_dir,omitempty"`
	TerminalPath string `json:"terminal_path,omitempty"`
	Login        *int64 `json:"login,omitempty"`
	Password     string `json:"password,omitempty"`
	Server       string `json:"server,omitempty"`
}

type InstallRequest struct {
	VPSID          string        `json:"vps_id"`
	InstallDir     string        `json:"install_dir,omitempty"`
	Bridge         *BridgeConfig `json:"bridge,omitempty"`
	MT5            *MT5Config    `json:"mt5,omitempty"`
	CallbackURL    string        `json:"callback_url,omitempty"`
	IdempotencyKey string        `json:"idempotency_key,omitempty"`
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values, body any, contentType string) (json.RawMessage, error) {
	if c == nil || c.baseURL == "" {
		return nil, errors.New("MT5 orchestrator URL belum dikonfigurasi")
	}
	target := c.baseURL + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	var reader io.Reader
	if body != nil {
		switch v := body.(type) {
		case []byte:
			reader = bytes.NewReader(v)
		case string:
			reader = strings.NewReader(v)
		default:
			raw, err := json.Marshal(v)
			if err != nil {
				return nil, fmt.Errorf("marshal request orchestrator: %w", err)
			}
			reader = bytes.NewReader(raw)
			if contentType == "" {
				contentType = "application/json"
			}
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, target, reader)
	if err != nil {
		return nil, fmt.Errorf("buat request orchestrator: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if c.apiKey != "" {
		req.Header.Set("X-API-Key", c.apiKey)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("hubungi orchestrator: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("baca response orchestrator: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, parseAPIError(resp.StatusCode, raw)
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return json.RawMessage("null"), nil
	}
	if !json.Valid(trimmed) {
		return nil, fmt.Errorf("response orchestrator bukan JSON valid (HTTP %d)", resp.StatusCode)
	}
	return json.RawMessage(trimmed), nil
}

func (c *Client) Health(ctx context.Context) (json.RawMessage, error) {
	return c.do(ctx, http.MethodGet, "/health/live", nil, nil, "")
}

func (c *Client) ListVPS(ctx context.Context) ([]VPS, error) {
	raw, err := c.do(ctx, http.MethodGet, "/api/v1/vps", nil, nil, "")
	if err != nil {
		return nil, err
	}
	var list []VPS
	if err := json.Unmarshal(raw, &list); err == nil {
		return list, nil
	}
	var wrapped struct {
		Items []VPS `json:"items"`
		VPS   []VPS `json:"vps"`
		Data  []VPS `json:"data"`
	}
	if err := json.Unmarshal(raw, &wrapped); err != nil {
		return nil, fmt.Errorf("decode daftar VPS orchestrator: %w", err)
	}
	switch {
	case wrapped.Items != nil:
		return wrapped.Items, nil
	case wrapped.VPS != nil:
		return wrapped.VPS, nil
	default:
		return wrapped.Data, nil
	}
}

func (c *Client) GetVPS(ctx context.Context, vpsID string) (*VPS, error) {
	raw, err := c.do(ctx, http.MethodGet, "/api/v1/vps/"+url.PathEscape(vpsID), nil, nil, "")
	if err != nil {
		return nil, err
	}
	var v VPS
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, fmt.Errorf("decode detail VPS orchestrator: %w", err)
	}
	return &v, nil
}

func (c *Client) CreateVPS(ctx context.Context, vpsID, name, ipAddress string) (*VPSCreateResponse, error) {
	payload := map[string]any{}
	if strings.TrimSpace(vpsID) != "" {
		payload["vps_id"] = strings.TrimSpace(vpsID)
	}
	if strings.TrimSpace(name) != "" {
		payload["name"] = strings.TrimSpace(name)
	}
	if strings.TrimSpace(ipAddress) != "" {
		payload["ip_address"] = strings.TrimSpace(ipAddress)
	}
	raw, err := c.do(ctx, http.MethodPost, "/api/v1/vps", nil, payload, "application/json")
	if err != nil {
		return nil, err
	}
	var out VPSCreateResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("decode response create VPS orchestrator: %w", err)
	}
	if out.VPSID == "" {
		return nil, errors.New("response orchestrator tidak memuat vps_id")
	}
	return &out, nil
}

func (c *Client) GetAgentConfig(ctx context.Context, vpsID, installDir string) (json.RawMessage, error) {
	q := url.Values{}
	if strings.TrimSpace(installDir) != "" {
		q.Set("install_dir", strings.TrimSpace(installDir))
	}
	return c.do(ctx, http.MethodGet, "/api/v1/vps/"+url.PathEscape(vpsID)+"/agent-config", q, nil, "")
}

func (c *Client) RotateAgentToken(ctx context.Context, vpsID string) (json.RawMessage, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/vps/"+url.PathEscape(vpsID)+"/agent-token/rotate", nil, nil, "")
}

// ListInstalls mengambil riwayat job install / update_env / remove_bridge
// dari orkestrator. Filter kosong berarti semua.
func (c *Client) ListInstalls(ctx context.Context, vpsID, status, kind string, includeRemoved bool) ([]InstallListItem, error) {
	q := url.Values{}
	if strings.TrimSpace(vpsID) != "" {
		q.Set("vps_id", strings.TrimSpace(vpsID))
	}
	if strings.TrimSpace(status) != "" {
		q.Set("status", strings.TrimSpace(status))
	}
	if strings.TrimSpace(kind) != "" {
		q.Set("kind", strings.TrimSpace(kind))
	}
	if includeRemoved {
		q.Set("include_removed", "true")
	}
	raw, err := c.do(ctx, http.MethodGet, "/api/v1/installs", q, nil, "")
	if err != nil {
		return nil, err
	}
	var list []InstallListItem
	if err := json.Unmarshal(raw, &list); err == nil {
		return list, nil
	}
	var wrapped struct {
		Items    []InstallListItem `json:"items"`
		Installs []InstallListItem `json:"installs"`
		Data     []InstallListItem `json:"data"`
	}
	if err := json.Unmarshal(raw, &wrapped); err != nil {
		return nil, fmt.Errorf("decode daftar install orchestrator: %w", err)
	}
	switch {
	case wrapped.Items != nil:
		return wrapped.Items, nil
	case wrapped.Installs != nil:
		return wrapped.Installs, nil
	default:
		return wrapped.Data, nil
	}
}

func (c *Client) CreateInstall(ctx context.Context, req InstallRequest) (json.RawMessage, error) {
	if strings.TrimSpace(req.VPSID) == "" {
		return nil, errors.New("vps_id wajib diisi")
	}
	return c.do(ctx, http.MethodPost, "/api/v1/installs", nil, req, "application/json")
}

func (c *Client) GetInstall(ctx context.Context, jobID string) (json.RawMessage, error) {
	return c.do(ctx, http.MethodGet, "/api/v1/installs/"+url.PathEscape(jobID), nil, nil, "")
}

func (c *Client) GetInstallEvents(ctx context.Context, jobID string) (json.RawMessage, error) {
	return c.do(ctx, http.MethodGet, "/api/v1/installs/"+url.PathEscape(jobID)+"/events", nil, nil, "")
}

func (c *Client) UploadVPSEnv(ctx context.Context, vpsID, filename, envContent, installDir string) (json.RawMessage, error) {
	if strings.TrimSpace(vpsID) == "" {
		return nil, errors.New("vps_id wajib diisi")
	}
	if strings.TrimSpace(envContent) == "" {
		return nil, errors.New("isi .env kosong")
	}
	if filename == "" {
		filename = ".env"
	}
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	part, err := mw.CreateFormFile("file", filename)
	if err != nil {
		return nil, fmt.Errorf("siapkan multipart .env: %w", err)
	}
	if _, err := part.Write([]byte(envContent)); err != nil {
		return nil, fmt.Errorf("tulis multipart .env: %w", err)
	}
	if strings.TrimSpace(installDir) != "" {
		if err := mw.WriteField("install_dir", strings.TrimSpace(installDir)); err != nil {
			return nil, fmt.Errorf("tulis install_dir: %w", err)
		}
	}
	if err := mw.Close(); err != nil {
		return nil, fmt.Errorf("tutup multipart .env: %w", err)
	}
	return c.do(ctx, http.MethodPost, "/api/v1/vps/"+url.PathEscape(vpsID)+"/env", nil, buf.Bytes(), mw.FormDataContentType())
}

func (c *Client) GetManifest(ctx context.Context) (json.RawMessage, error) {
	return c.do(ctx, http.MethodGet, "/api/v1/artifacts/manifest", nil, nil, "")
}

func (c *Client) BuildArtifacts(ctx context.Context, force bool) (json.RawMessage, error) {
	q := url.Values{}
	q.Set("force", strconv.FormatBool(force))
	return c.do(ctx, http.MethodPost, "/api/v1/artifacts/build", q, nil, "")
}

func (c *Client) DeleteVPS(ctx context.Context, vpsID string) (json.RawMessage, error) {
	if strings.TrimSpace(vpsID) == "" {
		return nil, errors.New("vps_id wajib diisi")
	}
	return c.do(ctx, http.MethodDelete, "/api/v1/vps/"+url.PathEscape(vpsID), nil, nil, "")
}

func (c *Client) DeleteVPSBridge(ctx context.Context, vpsID, installDir string, force bool) (json.RawMessage, error) {
	if strings.TrimSpace(vpsID) == "" {
		return nil, errors.New("vps_id wajib diisi")
	}
	q := url.Values{}
	if dir := strings.TrimSpace(installDir); dir != "" {
		q.Set("install_dir", dir)
	}
	if force {
		q.Set("force", "true")
	}
	return c.do(ctx, http.MethodDelete, "/api/v1/vps/"+url.PathEscape(vpsID)+"/bridge", q, nil, "")
}

func (c *Client) GetVPSEnv(ctx context.Context, vpsID string) (json.RawMessage, error) {
	if strings.TrimSpace(vpsID) == "" {
		return nil, errors.New("vps_id wajib diisi")
	}
	return c.do(ctx, http.MethodGet, "/api/v1/vps/"+url.PathEscape(vpsID)+"/env", nil, nil, "")
}

func (c *Client) GetInstallEnv(ctx context.Context, jobID string) (json.RawMessage, error) {
	if strings.TrimSpace(jobID) == "" {
		return nil, errors.New("job_id wajib diisi")
	}
	return c.do(ctx, http.MethodGet, "/api/v1/installs/"+url.PathEscape(jobID)+"/env", nil, nil, "")
}

func parseAPIError(status int, body []byte) error {
	msg := ""
	var payload struct {
		Detail  any    `json:"detail"`
		Message string `json:"message"`
		Error   string `json:"error"`
	}
	if err := json.Unmarshal(body, &payload); err == nil {
		switch v := payload.Detail.(type) {
		case string:
			msg = v
		case []any:
			parts := make([]string, 0, len(v))
			for _, item := range v {
				m, ok := item.(map[string]any)
				if !ok {
					continue
				}
				if s, ok := m["msg"].(string); ok && s != "" {
					if loc, ok := m["loc"].([]any); ok && len(loc) > 0 {
						parts = append(parts, fmt.Sprint(loc[len(loc)-1])+": "+s)
					} else {
						parts = append(parts, s)
					}
				}
			}
			msg = strings.Join(parts, "; ")
		}
		if msg == "" {
			msg = payload.Message
		}
		if msg == "" {
			msg = payload.Error
		}
	}
	if msg == "" {
		msg = strings.TrimSpace(string(body))
	}
	if len(msg) > 400 {
		msg = msg[:400] + "..."
	}
	if msg == "" {
		msg = http.StatusText(status)
	}
	return &APIError{Status: status, Message: msg}
}

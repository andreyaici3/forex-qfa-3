package orchestrator

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/model"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type fakeAccounts struct{}

func (fakeAccounts) OrchestratorAccount(ctx context.Context, id uuid.UUID) (*model.Account, string, error) {
	return &model.Account{ID: id, Name: "Acc", Login: "12345", Server: "Demo", Broker: "B", AccountType: model.AccountTypeDemo, Currency: model.CurrencyUSD}, "pass", nil
}

type fakeBridges struct{ deleted []uuid.UUID }

func (f *fakeBridges) Get(ctx context.Context, id uuid.UUID) (*model.Bridge, error) { return nil, nil }
func (f *fakeBridges) EnsureDeploymentBridge(ctx context.Context, id uuid.UUID, host string, port int, terminalPath ...string) (*model.Bridge, string, error) {
	return &model.Bridge{ID: uuid.New(), AccountID: id, Host: host, Port: port, Scheme: "http", DefaultMagic: 20260101, DefaultDeviationPoints: 20, DefaultComment: "mt5bridge", NotifyEnabled: true}, "key123456789012345", nil
}
func (f *fakeBridges) RenderEnv(ctx context.Context, id uuid.UUID) (string, error) {
	return "MT5_LOGIN=123\n", nil
}
func (f *fakeBridges) Delete(ctx context.Context, id uuid.UUID) error {
	f.deleted = append(f.deleted, id)
	return nil
}
func (f *fakeBridges) NotifySecrets(ctx context.Context, id uuid.UUID) (string, string, error) {
	return "tok", "sec", nil
}

func TestBridgeRemoveAndMonitoring(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var installBody map[string]any
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/installs" && r.URL.Query().Get("kind") == "remove_bridge":
			_, _ = w.Write([]byte(`[{"job_id":"job-rm-1","vps_id":"vps-01","kind":"remove_bridge","status":"running","config":{"source_job_id":"job-bridge"},"updated_at":"2026-12-29T10:00:00Z"}]`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/installs":
			_, _ = w.Write([]byte(`[{"job_id":"job-bridge","vps_id":"vps-01","kind":"install","status":"succeeded","bridge_port":12345,"bridge_host":"0.0.0.0","install_dir":"C:\\mt5\\acc-1\\bridge"}]`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/installs/job-bridge":
			_, _ = w.Write([]byte(`{"job_id":"job-bridge","vps_id":"vps-01","status":"succeeded","config":{"install_dir":"C:\\mt5\\acc-1\\bridge"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/installs/job-rm-1":
			_, _ = w.Write([]byte(`{"job_id":"job-rm-1","vps_id":"vps-01","status":"running","config":{"kind":"remove_bridge","source_job_id":"job-bridge"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/installs/job-rm-1/events":
			_, _ = w.Write([]byte(`[{"step":"removing_bridge","progress":50,"message":"hapus folder"}]`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/installs":
			_ = json.NewDecoder(r.Body).Decode(&installBody)
			_, _ = w.Write([]byte(`{"job_id":"job-new","status":"queued"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/vps/vps-01":
			_, _ = w.Write([]byte(`{"id":"vps-01","name":"VPS","ip_address":"203.0.113.10","token_prefix":"abc","created_at":"2026-12-26T00:00:00Z"}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/api/v1/vps/vps-01/bridge":
			if r.URL.Query().Get("install_dir") != `C:\mt5\acc-1\bridge` {
				w.WriteHeader(422)
				_, _ = w.Write([]byte(`{"detail":"install_dir salah"}`))
				return
			}
			w.WriteHeader(http.StatusAccepted)
			if r.URL.Query().Get("force") == "true" {
				_, _ = w.Write([]byte(`{"job_id":null,"status":"removed","forced":true,"vps_id":"vps-01","install_dir":"C:\\mt5\\acc-1\\bridge","source_job_id":"job-bridge","message":"hapus paksa"}`))
				return
			}
			_, _ = w.Write([]byte(`{"job_id":"job-rm-1","status":"queued","vps_id":"vps-01","install_dir":"C:\\mt5\\acc-1\\bridge","source_job_id":"job-bridge","message":"antri"}`))
		default:
			w.WriteHeader(404)
			_, _ = w.Write([]byte(`{"detail":"not found"}`))
		}
	}))
	defer upstream.Close()

	bridges := &fakeBridges{}
	h := NewHandler(NewClient(upstream.URL, "key", 5*time.Second), nil, fakeAccounts{}, bridges, nil)
	router := gin.New()
	group := router.Group("/api/v1/admin/orchestrator")
	h.RegisterRoutes(group)

	do := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	rec := do(http.MethodDelete, "/api/v1/admin/orchestrator/vps/vps-01/bridge?job_id=job-bridge", "")
	if rec.Code != http.StatusAccepted || !strings.Contains(rec.Body.String(), `"job_id":"job-rm-1"`) {
		t.Fatalf("remove = %d %s", rec.Code, rec.Body.String())
	}
	rec = do(http.MethodDelete, "/api/v1/admin/orchestrator/vps/vps-01/bridge?job_id=job-bridge", "")
	if rec.Code != http.StatusAccepted || !strings.Contains(rec.Body.String(), `"existing":true`) {
		t.Fatalf("remove existing = %d %s", rec.Code, rec.Body.String())
	}
	rec = do(http.MethodDelete, "/api/v1/admin/orchestrator/vps/vps-01/bridge?job_id=job-bridge&force=true", "")
	if rec.Code != http.StatusAccepted || !strings.Contains(rec.Body.String(), `"forced":true`) {
		t.Fatalf("remove force = %d %s", rec.Code, rec.Body.String())
	}
	rec = do(http.MethodGet, "/api/v1/admin/orchestrator/installs", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"removal"`) || !strings.Contains(rec.Body.String(), `"step":"removing_bridge"`) {
		t.Fatalf("list = %d %s", rec.Code, rec.Body.String())
	}

	// Payload install menyertakan notify + extra_env default trading.
	rec = do(http.MethodPost, "/api/v1/admin/orchestrator/mt5-accounts/"+uuid.New().String()+"/install", `{"vps_id":"vps-01","bridge_port":12346}`)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("install = %d %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Data struct {
			JobID string `json:"job_id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp.Data.JobID != "job-new" {
		t.Fatalf("job kosong: %s", rec.Body.String())
	}
	bridge, _ := installBody["bridge"].(map[string]any)
	notify, _ := bridge["notify"].(map[string]any)
	extra, _ := bridge["extra_env"].(map[string]any)
	if notify["telegram_token"] != "tok" || notify["webhook_secret"] != "sec" || extra["MT5_DEFAULT_MAGIC"] != "20260101" {
		t.Fatalf("payload install tidak lengkap: %+v", bridge)
	}
	_ = fmt.Sprint()
}

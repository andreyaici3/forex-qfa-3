package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestClientContract(t *testing.T) {
	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.Method+" "+r.URL.RequestURI())
		if r.Header.Get("X-API-Key") != "secret-key" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"detail":"API key salah"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/health/live":
			_, _ = w.Write([]byte(`{"ok":true}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/vps":
			_, _ = w.Write([]byte(`[{"id":"vps-01","name":"VPS Jakarta","ip_address":"203.0.113.10","last_ip":"203.0.113.10","token_prefix":"AbCdEfGh","created_at":"2026-12-26T00:00:00Z","last_seen_at":"2026-12-26T01:00:00Z"}]`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/vps/vps-01":
			_, _ = w.Write([]byte(`{"id":"vps-01","name":"VPS Jakarta","ip_address":"203.0.113.10","last_ip":"198.51.100.2","token_prefix":"AbCdEfGh","created_at":"2026-12-26T00:00:00Z"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/vps":
			body, _ := io.ReadAll(r.Body)
			var req map[string]any
			_ = json.Unmarshal(body, &req)
			if req["vps_id"] != "vps-02" || req["name"] != "VPS Baru" || req["ip_address"] != "203.0.113.20" {
				w.WriteHeader(422)
				_, _ = w.Write([]byte(`{"detail":"bad vps"}`))
				return
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"vps_id":"vps-02","name":"VPS Baru","ip_address":"203.0.113.20","agent_token":"AGENT_SECRET","created_at":"2026-12-26T00:00:00Z"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/vps/vps-01/agent-config":
			if r.URL.Query().Get("install_dir") != `C:\agent` {
				w.WriteHeader(422)
				_, _ = w.Write([]byte(`{"detail":"install_dir salah"}`))
				return
			}
			_, _ = w.Write([]byte(`{"orchestrator_url":"http://orch","vps_id":"vps-01","agent_token":"AGENT_SECRET"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/vps/vps-01/agent-token/rotate":
			_, _ = w.Write([]byte(`{"vps_id":"vps-01","agent_token":"NEW_TOKEN","rotated_at":"2026-12-26T00:00:00Z","message":"ok","config_url":"/api/v1/vps/vps-01/agent-config"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/vps/vps-01/env":
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				w.WriteHeader(400)
				_, _ = w.Write([]byte(`{"detail":"multipart salah"}`))
				return
			}
			if got := r.FormValue("install_dir"); got != `C:\mt5bridge` {
				w.WriteHeader(422)
				_, _ = w.Write([]byte(`{"detail":"install_dir salah"}`))
				return
			}
			f, _, err := r.FormFile("file")
			if err != nil {
				w.WriteHeader(400)
				_, _ = w.Write([]byte(`{"detail":"file kosong"}`))
				return
			}
			data, _ := io.ReadAll(f)
			_ = f.Close()
			if !strings.Contains(string(data), "MT5_LOGIN=123") {
				w.WriteHeader(422)
				_, _ = w.Write([]byte(`{"detail":"isi env salah"}`))
				return
			}
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"job_id":"job-env-1","status":"queued","vps_id":"vps-01","install_dir":"C:\\mt5bridge","env_path":"C:\\mt5bridge\\.env","sha256":"abc","message":"antri"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/installs":
			body, _ := io.ReadAll(r.Body)
			var req map[string]any
			_ = json.Unmarshal(body, &req)
			if req["vps_id"] != "vps-01" {
				w.WriteHeader(422)
				_, _ = w.Write([]byte(`{"detail":"vps_id kosong"}`))
				return
			}
			bridge, _ := req["bridge"].(map[string]any)
			mt5cfg, _ := req["mt5"].(map[string]any)
			if bridge["mode"] != "production" || bridge["port"] != float64(8050) || mt5cfg["login"] != float64(12345) {
				w.WriteHeader(422)
				_, _ = w.Write([]byte(`{"detail":"payload install salah"}`))
				return
			}
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"job_id":"job-1","status":"queued"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/installs" && r.URL.Query().Get("kind") == "remove_bridge":
			_, _ = w.Write([]byte(`[{"job_id":"job-rm-1","vps_id":"vps-01","kind":"remove_bridge","status":"running","config":{"source_job_id":"job-1"},"updated_at":"2026-12-29T10:00:00Z"}]`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/installs":
			if r.URL.Query().Get("vps_id") != "vps-01" || r.URL.Query().Get("kind") != "install" {
				w.WriteHeader(422)
				_, _ = w.Write([]byte(`{"detail":"filter salah"}`))
				return
			}
			_, _ = w.Write([]byte(`[{"job_id":"job-1","vps_id":"vps-01","vps_ip_address":"203.0.113.10","kind":"install","status":"succeeded","bridge_host":"0.0.0.0","bridge_port":12345,"install_dir":"C:\\mt5bridge\\acc-1","mt5_login":123456,"mt5_server":"Demo","created_at":"2026-12-26T00:00:00Z"}]`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/installs/job-rm-1":
			_, _ = w.Write([]byte(`{"job_id":"job-rm-1","vps_id":"vps-01","status":"running","config":{"kind":"remove_bridge","source_job_id":"job-1"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/installs/job-rm-1/events":
			_, _ = w.Write([]byte(`[{"step":"queued","progress":0,"message":"antri"},{"step":"removing_bridge","progress":50,"message":"hapus folder"}]`))
		case r.Method == http.MethodDelete && r.URL.Path == "/api/v1/vps/vps-01/bridge":
			if r.URL.Query().Get("install_dir") != `C:\mt5\acc-1\bridge` {
				w.WriteHeader(422)
				_, _ = w.Write([]byte(`{"detail":"install_dir salah"}`))
				return
			}
			if r.URL.Query().Get("force") == "true" {
				w.WriteHeader(http.StatusAccepted)
				_, _ = w.Write([]byte(`{"job_id":null,"status":"removed","forced":true,"vps_id":"vps-01","install_dir":"C:\\mt5\\acc-1\\bridge","source_job_id":"job-1","message":"hapus paksa"}`))
				return
			}
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"job_id":"job-rm-1","status":"queued","vps_id":"vps-01","install_dir":"C:\\mt5\\acc-1\\bridge","source_job_id":"job-1","message":"antri"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/installs/job-1":
			_, _ = w.Write([]byte(`{"job_id":"job-1","status":"running","vps_id":"vps-01"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/installs/job-1/events":
			_, _ = w.Write([]byte(`[{"step":"install_mt5","status":"running","progress":50,"message":"copying"}]`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/artifacts/manifest":
			_, _ = w.Write([]byte(`{"version":"1","files":[]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/artifacts/build":
			if r.URL.Query().Get("force") != "true" {
				w.WriteHeader(422)
				_, _ = w.Write([]byte(`{"detail":"force salah"}`))
				return
			}
			_, _ = w.Write([]byte(`{"status":"built","job_id":"build-1"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/vps/vps-404/agent-config":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"detail":"VPS tidak ditemukan"}`))
		default:
			w.WriteHeader(404)
			_, _ = w.Write([]byte(`{"detail":"not found"}`))
		}
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "secret-key", 5*time.Second)
	if !c.Configured() {
		t.Fatal("client harus configured")
	}
	ctx := context.Background()
	if _, err := c.Health(ctx); err != nil {
		t.Fatalf("Health: %v", err)
	}
	vpsList, err := c.ListVPS(ctx)
	if err != nil || len(vpsList) != 1 || vpsList[0].ID != "vps-01" || vpsList[0].LastSeenAt == nil || vpsList[0].IPAddress == nil || *vpsList[0].IPAddress != "203.0.113.10" {
		t.Fatalf("ListVPS = %+v, %v", vpsList, err)
	}
	vpsDetail, err := c.GetVPS(ctx, "vps-01")
	if err != nil || vpsDetail.LastIP == nil || *vpsDetail.LastIP != "198.51.100.2" {
		t.Fatalf("GetVPS = %+v, %v", vpsDetail, err)
	}
	created, err := c.CreateVPS(ctx, "vps-02", "VPS Baru", "203.0.113.20")
	if err != nil || created.AgentToken != "AGENT_SECRET" || created.IPAddress == nil || *created.IPAddress != "203.0.113.20" {
		t.Fatalf("CreateVPS = %+v, %v", created, err)
	}
	installs, err := c.ListInstalls(ctx, "vps-01", "", "install", false)
	if err != nil || len(installs) != 1 || installs[0].JobID != "job-1" || installs[0].BridgePort == nil || *installs[0].BridgePort != 12345 || installs[0].VPSIPAddress == nil {
		t.Fatalf("ListInstalls = %+v, %v", installs, err)
	}
	cfg, err := c.GetAgentConfig(ctx, "vps-01", `C:\agent`)
	if err != nil || !strings.Contains(string(cfg), "AGENT_SECRET") {
		t.Fatalf("GetAgentConfig = %s, %v", cfg, err)
	}
	rot, err := c.RotateAgentToken(ctx, "vps-01")
	if err != nil || !strings.Contains(string(rot), "NEW_TOKEN") {
		t.Fatalf("RotateAgentToken = %s, %v", rot, err)
	}
	login := int64(12345)
	job, err := c.CreateInstall(ctx, InstallRequest{
		VPSID: "vps-01", InstallDir: `C:\mt5bridge`,
		Bridge: &BridgeConfig{Host: "127.0.0.1", Port: 8050, Mode: "production"},
		MT5:    &MT5Config{TargetDir: `C:\Program Files\MetaTrader 5`, Login: &login, Password: "rahasia", Server: "Broker-Demo"},
	})
	if err != nil || !strings.Contains(string(job), `"job-1"`) {
		t.Fatalf("CreateInstall = %s, %v", job, err)
	}
	gotJob, err := c.GetInstall(ctx, "job-1")
	if err != nil || !strings.Contains(string(gotJob), `"running"`) {
		t.Fatalf("GetInstall = %s, %v", gotJob, err)
	}
	events, err := c.GetInstallEvents(ctx, "job-1")
	if err != nil || !strings.Contains(string(events), "install_mt5") {
		t.Fatalf("GetInstallEvents = %s, %v", events, err)
	}
	up, err := c.UploadVPSEnv(ctx, "vps-01", "mt5.env", "MT5_LOGIN=123\n", `C:\mt5bridge`)
	if err != nil || !strings.Contains(string(up), "job-env-1") {
		t.Fatalf("UploadVPSEnv = %s, %v", up, err)
	}
	removed, err := c.DeleteVPSBridge(ctx, "vps-01", `C:\mt5\acc-1\bridge`, false)
	if err != nil || !strings.Contains(string(removed), "job-rm-1") {
		t.Fatalf("DeleteVPSBridge = %s, %v", removed, err)
	}
	forced, err := c.DeleteVPSBridge(ctx, "vps-01", `C:\mt5\acc-1\bridge`, true)
	if err != nil || !strings.Contains(string(forced), `"forced":true`) {
		t.Fatalf("DeleteVPSBridge force = %s, %v", forced, err)
	}
	if _, err := c.GetManifest(ctx); err != nil {
		t.Fatalf("GetManifest: %v", err)
	}
	if _, err := c.BuildArtifacts(ctx, true); err != nil {
		t.Fatalf("BuildArtifacts: %v", err)
	}

	_, err = c.GetAgentConfig(ctx, "vps-404", "")
	var ae *APIError
	if !errors.As(err, &ae) || ae.Status != 404 || !strings.Contains(ae.Message, "tidak ditemukan") {
		t.Fatalf("error 404 = %v", err)
	}
	_ = calls
}

func TestClientNotConfiguredAndAPIError(t *testing.T) {
	c := NewClient("http://example.invalid", "", time.Second)
	if c.Configured() {
		t.Fatal("tanpa API key tidak boleh configured")
	}
	if _, err := c.ListVPS(context.Background()); err == nil {
		t.Fatal("ListVPS tanpa key harus error")
	}
	// FastAPI validation error array harus terbaca jelas.
	err := parseAPIError(422, []byte(`{"detail":[{"loc":["body","vps_id"],"msg":"field required","type":"missing"}]}`))
	var ae *APIError
	if !errors.As(err, &ae) || ae.Status != 422 || !strings.Contains(ae.Message, "vps_id") {
		t.Fatalf("parseAPIError = %v", err)
	}
}

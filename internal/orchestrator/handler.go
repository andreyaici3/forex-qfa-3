package orchestrator

import (
	"context"
	crand "crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"strconv"
	"strings"

	"github.com/andreyaici3/forex-qfa-3/internal/http/response"
	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/model"
	mt5Service "github.com/andreyaici3/forex-qfa-3/internal/metatrader5/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AccountProvider interface {
	OrchestratorAccount(ctx context.Context, id uuid.UUID) (*model.Account, string, error)
}

type BridgeProvider interface {
	Get(ctx context.Context, accountID uuid.UUID) (*model.Bridge, error)
	EnsureDeploymentBridge(ctx context.Context, accountID uuid.UUID, host string, port int, terminalPath ...string) (*model.Bridge, string, error)
	RenderEnv(ctx context.Context, accountID uuid.UUID) (string, error)
	Delete(ctx context.Context, accountID uuid.UUID) error
	NotifySecrets(ctx context.Context, accountID uuid.UUID) (telegramToken, webhookSecret string, err error)
}

type CreateVPSRequest struct {
	VPSID     string `json:"vps_id"`
	Name      string `json:"name"`
	IPAddress string `json:"ip_address"`
}

type UploadEnvRequest struct {
	MT5AccountID string `json:"mt5_account_id"`
	InstallDir   string `json:"install_dir"`
}

type InstallAccountRequest struct {
	VPSID      string `json:"vps_id"`
	BridgePort int    `json:"bridge_port"`
	TargetDir  string `json:"target_dir"`
	InstallDir string `json:"install_dir"`
}

type Handler struct {
	client   *Client
	db       *pgxpool.Pool
	accounts AccountProvider
	bridges  BridgeProvider
	logger   *slog.Logger
}

func NewHandler(
	client *Client,
	db *pgxpool.Pool,
	accounts AccountProvider,
	bridges BridgeProvider,
	logger *slog.Logger,
) *Handler {
	if logger == nil {
		logger = slog.Default()
	}
	return &Handler{client: client, db: db, accounts: accounts, bridges: bridges, logger: logger}
}

// RegisterRoutes mounts admin-only orchestrator routes on the given group
// (normally /api/v1/admin/orchestrator with admin auth middleware applied).
func (h *Handler) RegisterRoutes(group *gin.RouterGroup) {
	group.GET("/status", h.handleStatus)
	group.GET("/vps", h.handleListVPS)
	group.POST("/vps", h.handleCreateVPS)
	group.GET("/vps/:vps_id", h.handleGetVPS)
	group.DELETE("/vps/:vps_id", h.handleDeleteVPS)
	group.DELETE("/vps/:vps_id/bridge", h.handleDeleteVPSBridge)
	group.GET("/vps/:vps_id/env", h.handleGetVPSEnv)
	group.GET("/vps/:vps_id/agent-config", h.handleAgentConfig)
	group.POST("/vps/:vps_id/rotate-token", h.handleRotateToken)
	group.POST("/vps/:vps_id/upload-env", h.handleUploadEnv)
	group.GET("/vps/:vps_id/ports", h.handleVPSPorts)
	group.POST("/mt5-accounts/:account_id/install", h.handleInstallAccount)
	group.GET("/installs", h.handleListInstalls)
	group.POST("/installs", h.handleCreateInstall)
	group.GET("/installs/:job_id", h.handleGetInstall)
	group.GET("/installs/:job_id/events", h.handleGetInstallEvents)
	group.GET("/installs/:job_id/env", h.handleGetInstallEnv)
	group.GET("/artifacts/manifest", h.handleManifest)
	group.POST("/artifacts/build", h.handleBuildArtifacts)
}

func (h *Handler) configured() bool {
	return h.client != nil && h.client.Configured()
}

func (h *Handler) requireConfigured(c *gin.Context) bool {
	if !h.configured() {
		response.Error(c, http.StatusServiceUnavailable, "MT5 orchestrator belum dikonfigurasi: isi MT5_ORCHESTRATOR_URL dan MT5_ORCHESTRATOR_API_KEY di .env server lalu restart")
		return false
	}
	return true
}

func writeOrchError(c *gin.Context, err error) {
	var ae *APIError
	if errors.As(err, &ae) {
		status := ae.Status
		if status < 400 || status > 599 {
			status = http.StatusBadGateway
		}
		response.Error(c, status, "orkestrator: "+ae.Message)
		return
	}
	response.Error(c, http.StatusBadGateway, "orkestrator gagal: "+err.Error())
}

func decodeBody(c *gin.Context, dst any) error {
	raw, err := io.ReadAll(io.LimitReader(c.Request.Body, 1<<20))
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, dst)
}

// handleStatus godoc
// @Summary Get orchestrator status
// @Description Returns orchestrator configuration and health status.
// @Tags Orchestrator
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Router /api/v1/admin/orchestrator/status [get]
func (h *Handler) handleStatus(c *gin.Context) {
	baseURL := ""
	if h.client != nil {
		baseURL = h.client.BaseURL()
	}
	data := map[string]any{
		"configured": h.configured(),
		"base_url":   baseURL,
		"docs_url":   strings.TrimRight(baseURL, "/") + "/docs",
	}
	if h.configured() {
		health, err := h.client.Health(c.Request.Context())
		if err != nil {
			data["healthy"] = false
			data["health_error"] = err.Error()
		} else {
			data["healthy"] = true
			data["health"] = health
		}
	}
	response.Success(c, http.StatusOK, "Orchestrator status retrieved successfully", data)
}

// handleListVPS godoc
// @Summary List orchestrator VPS
// @Tags Orchestrator
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 502 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/orchestrator/vps [get]
func (h *Handler) handleListVPS(c *gin.Context) {
	if !h.requireConfigured(c) {
		return
	}
	list, err := h.client.ListVPS(c.Request.Context())
	if err != nil {
		writeOrchError(c, err)
		return
	}
	if list == nil {
		list = []VPS{}
	}
	response.Success(c, http.StatusOK, "VPS list retrieved successfully", gin.H{"vps": list})
}

// handleGetVPS godoc
// @Summary Get orchestrator VPS
// @Tags Orchestrator
// @Produce json
// @Security BearerAuth
// @Param vps_id path string true "VPS ID"
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 502 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/orchestrator/vps/{vps_id} [get]
func (h *Handler) handleGetVPS(c *gin.Context) {
	if !h.requireConfigured(c) {
		return
	}
	vpsID := strings.TrimSpace(c.Param("vps_id"))
	if vpsID == "" {
		response.BadRequest(c, "vps_id wajib diisi")
		return
	}
	vps, err := h.client.GetVPS(c.Request.Context(), vpsID)
	if err != nil {
		writeOrchError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "VPS retrieved successfully", gin.H{"vps": vps})
}

// handleCreateVPS godoc
// @Summary Register orchestrator VPS
// @Tags Orchestrator
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateVPSRequest true "VPS payload"
// @Success 201 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 502 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/orchestrator/vps [post]
func (h *Handler) handleCreateVPS(c *gin.Context) {
	if !h.requireConfigured(c) {
		return
	}
	var req CreateVPSRequest
	if err := decodeBody(c, &req); err != nil {
		response.BadRequest(c, "request tidak valid")
		return
	}
	res, err := h.client.CreateVPS(c.Request.Context(), req.VPSID, req.Name, req.IPAddress)
	if err != nil {
		writeOrchError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, "VPS registered successfully", gin.H{"vps": res})
}

// handleDeleteVPS godoc
// @Summary Delete orchestrator VPS
// @Tags Orchestrator
// @Produce json
// @Security BearerAuth
// @Param vps_id path string true "VPS ID"
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 502 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/orchestrator/vps/{vps_id} [delete]
func (h *Handler) handleDeleteVPS(c *gin.Context) {
	if !h.requireConfigured(c) {
		return
	}
	vpsID := strings.TrimSpace(c.Param("vps_id"))
	if vpsID == "" {
		response.BadRequest(c, "vps_id wajib diisi")
		return
	}
	res, err := h.client.DeleteVPS(c.Request.Context(), vpsID)
	if err != nil {
		writeOrchError(c, err)
		return
	}
	if err := h.deleteDeploymentsForVPS(c.Request.Context(), vpsID); err != nil {
		response.InternalServerError(c, "VPS dihapus di orkestrator tetapi gagal bersihkan deployment lokal: "+err.Error())
		return
	}
	response.Success(c, http.StatusOK, "VPS deleted successfully", gin.H{"result": res})
}

// handleDeleteVPSBridge godoc
// @Summary Remove bridge from an orchestrator VPS
// @Tags Orchestrator
// @Produce json
// @Security BearerAuth
// @Param vps_id path string true "VPS ID"
// @Param install_dir query string false "Install dir"
// @Success 202 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 502 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/orchestrator/vps/{vps_id}/bridge [delete]
func (h *Handler) handleDeleteVPSBridge(c *gin.Context) {
	if !h.requireConfigured(c) {
		return
	}
	vpsID := strings.TrimSpace(c.Param("vps_id"))
	if vpsID == "" {
		response.BadRequest(c, "vps_id wajib diisi")
		return
	}
	installDir := strings.TrimSpace(c.Query("install_dir"))
	jobID := strings.TrimSpace(c.Query("job_id"))
	force, _ := strconv.ParseBool(strings.TrimSpace(c.Query("force")))
	if !force && jobID != "" {
		if existingJob, existingStatus := h.removeBridgeJobIDForInstall(c.Request.Context(), vpsID, jobID); existingJob != "" && existingStatus != "succeeded" {
			response.Success(c, http.StatusAccepted, "Bridge removal already queued", gin.H{
				"vps_id": vpsID, "job_id": existingJob, "source_job_id": jobID,
				"install_dir": installDir, "existing": true,
			})
			return
		}
	}
	if installDir == "" && jobID != "" {
		jobRaw, err := h.client.GetInstall(c.Request.Context(), jobID)
		if err != nil {
			writeOrchError(c, err)
			return
		}
		if jobVPS := rawField(jobRaw, "vps_id"); jobVPS != "" && jobVPS != vpsID {
			response.BadRequest(c, fmt.Sprintf("job %s bukan milik VPS %s", jobID, vpsID))
			return
		}
		installDir = installDirFromJob(jobRaw)
		if installDir == "" {
			response.BadRequest(c, fmt.Sprintf("install_dir tidak ditemukan pada job %s", jobID))
			return
		}
	}
	res, err := h.client.DeleteVPSBridge(c.Request.Context(), vpsID, installDir, force)
	if err != nil {
		writeOrchError(c, err)
		return
	}
	newJobID := rawField(res, "job_id")
	sourceJobID := rawField(res, "source_job_id")
	if sourceJobID != "" && rawBool(res, "forced") {
		_ = h.markDeploymentRemoved(c.Request.Context(), sourceJobID)
		_ = h.clearDeploymentAccountBridge(c.Request.Context(), sourceJobID)
	}
	data := gin.H{
		"vps_id": vpsID, "job_id": newJobID, "source_job_id": sourceJobID,
		"install_dir": installDir, "result": res, "forced": rawBool(res, "forced"),
	}
	if dir := rawField(res, "install_dir"); dir != "" {
		data["install_dir"] = dir
	}
	if acctDir := rawField(res, "account_dir"); acctDir != "" {
		data["account_dir"] = acctDir
	}
	h.logger.Info("orchestrator bridge remove requested",
		"vps_id", vpsID, "install_dir", installDir, "job_id", newJobID,
		"source_job_id", sourceJobID, "force", force)
	response.Success(c, http.StatusAccepted, "Bridge removal queued successfully", data)
}

// removeBridgeJobIDForInstall mencari job remove_bridge yang masih berjalan
// untuk install sumber supaya request berulang idempoten (tidak 409).
func (h *Handler) removeBridgeJobIDForInstall(ctx context.Context, vpsID, sourceJobID string) (string, string) {
	if !h.configured() || sourceJobID == "" {
		return "", ""
	}
	list, err := h.client.ListInstalls(ctx, vpsID, "", "remove_bridge", true)
	if err != nil {
		return "", ""
	}
	for _, it := range list {
		if it.Status == "failed" {
			continue
		}
		source := removalSourceJobID(it)
		if source == "" {
			if raw, err := h.client.GetInstall(ctx, it.JobID); err == nil {
				source = removalSourceFromJobRaw(raw)
			}
		}
		if source == sourceJobID {
			return it.JobID, it.Status
		}
	}
	return "", ""
}

func removalSourceFromJobRaw(raw json.RawMessage) string {
	var payload struct {
		Config json.RawMessage `json:"config"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return ""
	}
	return rawField(payload.Config, "source_job_id")
}

func installDirFromJob(raw json.RawMessage) string {
	if dir := rawField(raw, "install_dir"); dir != "" {
		return dir
	}
	var payload struct {
		Config json.RawMessage `json:"config"`
		Result json.RawMessage `json:"result"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return ""
	}
	for _, nested := range []json.RawMessage{payload.Result, payload.Config} {
		if len(nested) == 0 {
			continue
		}
		if dir := rawField(nested, "install_dir"); dir != "" {
			return dir
		}
	}
	return ""
}

// handleGetVPSEnv godoc
// @Summary Get orchestrator VPS env
// @Tags Orchestrator
// @Produce json
// @Security BearerAuth
// @Param vps_id path string true "VPS ID"
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 502 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/orchestrator/vps/{vps_id}/env [get]
func (h *Handler) handleGetVPSEnv(c *gin.Context) {
	if !h.requireConfigured(c) {
		return
	}
	vpsID := strings.TrimSpace(c.Param("vps_id"))
	if vpsID == "" {
		response.BadRequest(c, "vps_id wajib diisi")
		return
	}
	res, err := h.client.GetVPSEnv(c.Request.Context(), vpsID)
	if err != nil {
		writeOrchError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "VPS env retrieved successfully", gin.H{"env": res})
}

// handleAgentConfig godoc
// @Summary Get orchestrator VPS agent config
// @Tags Orchestrator
// @Produce json
// @Security BearerAuth
// @Param vps_id path string true "VPS ID"
// @Param install_dir query string false "Install dir"
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 502 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/orchestrator/vps/{vps_id}/agent-config [get]
func (h *Handler) handleAgentConfig(c *gin.Context) {
	if !h.requireConfigured(c) {
		return
	}
	vpsID := strings.TrimSpace(c.Param("vps_id"))
	if vpsID == "" {
		response.BadRequest(c, "vps_id wajib diisi")
		return
	}
	installDir := strings.TrimSpace(c.Query("install_dir"))
	if installDir == "" {
		installDir = `C:\mt5agent`
	}
	cfg, err := h.client.GetAgentConfig(c.Request.Context(), vpsID, installDir)
	if err != nil {
		writeOrchError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Agent config retrieved successfully", gin.H{
		"vps_id": vpsID, "install_dir": installDir, "config": cfg,
	})
}

// handleRotateToken godoc
// @Summary Rotate orchestrator VPS agent token
// @Tags Orchestrator
// @Produce json
// @Security BearerAuth
// @Param vps_id path string true "VPS ID"
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 502 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/orchestrator/vps/{vps_id}/rotate-token [post]
func (h *Handler) handleRotateToken(c *gin.Context) {
	if !h.requireConfigured(c) {
		return
	}
	vpsID := strings.TrimSpace(c.Param("vps_id"))
	if vpsID == "" {
		response.BadRequest(c, "vps_id wajib diisi")
		return
	}
	res, err := h.client.RotateAgentToken(c.Request.Context(), vpsID)
	if err != nil {
		writeOrchError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Agent token rotated successfully", gin.H{"token": res})
}

// handleUploadEnv godoc
// @Summary Upload bridge env to orchestrator VPS
// @Tags Orchestrator
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param vps_id path string true "VPS ID"
// @Param request body UploadEnvRequest true "Upload env payload"
// @Success 202 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Failure 502 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/orchestrator/vps/{vps_id}/upload-env [post]
func (h *Handler) handleUploadEnv(c *gin.Context) {
	if !h.requireConfigured(c) {
		return
	}
	vpsID := strings.TrimSpace(c.Param("vps_id"))
	if vpsID == "" {
		response.BadRequest(c, "vps_id wajib diisi")
		return
	}
	if h.bridges == nil {
		response.Error(c, http.StatusServiceUnavailable, "service bridge tidak tersedia")
		return
	}
	var req UploadEnvRequest
	if err := decodeBody(c, &req); err != nil {
		response.BadRequest(c, "request tidak valid")
		return
	}
	accountID, err := uuid.Parse(strings.TrimSpace(req.MT5AccountID))
	if err != nil {
		response.BadRequest(c, "mt5_account_id tidak valid")
		return
	}
	envContent, err := h.bridges.RenderEnv(c.Request.Context(), accountID)
	if err != nil {
		switch {
		case errors.Is(err, mt5Service.ErrAccountNotFound):
			response.NotFound(c, "akun MT5 tidak ditemukan")
		case errors.Is(err, mt5Service.ErrBridgeNotFound):
			response.NotFound(c, "bridge akun MT5 belum dibuat")
		default:
			h.logger.Error("failed to prepare bridge env", "error", err, "account_id", accountID)
			response.InternalServerError(c, "gagal menyiapkan .env akun")
		}
		return
	}
	installDir := strings.TrimSpace(req.InstallDir)
	if installDir == "" {
		jobID, localDir, _ := h.latestDeployment(c.Request.Context(), vpsID, accountID)
		if localDir != "" {
			installDir = localDir
		}
		if jobID != "" && h.configured() {
			if list, lerr := h.client.ListInstalls(c.Request.Context(), vpsID, "", "install", false); lerr == nil {
				for i := range list {
					if list[i].JobID == jobID && list[i].InstallDir != nil && strings.TrimSpace(*list[i].InstallDir) != "" {
						installDir = strings.TrimSpace(*list[i].InstallDir)
						break
					}
				}
			}
		}
	}
	filename := "mt5-bridge-" + accountID.String() + ".env"
	res, err := h.client.UploadVPSEnv(c.Request.Context(), vpsID, filename, envContent, installDir)
	if err != nil {
		writeOrchError(c, err)
		return
	}
	jobID := rawField(res, "job_id")
	h.logger.Info("orchestrator env uploaded", "vps_id", vpsID, "account_id", accountID, "job_id", jobID)
	if jobID != "" {
		response.Success(c, http.StatusAccepted, "Bridge env uploaded successfully", gin.H{"result": res, "job_id": jobID})
		return
	}
	response.Success(c, http.StatusAccepted, "Bridge env uploaded successfully", gin.H{"result": res})
}

// handleCreateInstall godoc
// @Summary Create install job
// @Tags Orchestrator
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body InstallRequest true "Install payload"
// @Success 202 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 502 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/orchestrator/installs [post]
func (h *Handler) handleCreateInstall(c *gin.Context) {
	if !h.requireConfigured(c) {
		return
	}
	var req InstallRequest
	if err := decodeBody(c, &req); err != nil {
		response.BadRequest(c, "request tidak valid")
		return
	}
	req.VPSID = strings.TrimSpace(req.VPSID)
	if req.VPSID == "" {
		response.BadRequest(c, "vps_id wajib diisi")
		return
	}
	if req.Bridge != nil {
		if req.Bridge.Mode != "" && req.Bridge.Mode != "production" && req.Bridge.Mode != "development" {
			response.BadRequest(c, "bridge.mode harus production atau development")
			return
		}
		if req.Bridge.Port != 0 && (req.Bridge.Port < 1 || req.Bridge.Port > 65535) {
			response.BadRequest(c, "bridge.port harus 1-65535")
			return
		}
	}
	res, err := h.client.CreateInstall(c.Request.Context(), req)
	if err != nil {
		writeOrchError(c, err)
		return
	}
	jobID := rawField(res, "job_id")
	if jobID == "" {
		jobID = rawField(res, "id")
	}
	response.Success(c, http.StatusAccepted, "Install job created successfully", gin.H{"job": res, "job_id": jobID})
}

// handleListInstalls godoc
// @Summary List install jobs
// @Tags Orchestrator
// @Produce json
// @Security BearerAuth
// @Param vps_id query string false "VPS ID"
// @Param status query string false "Status"
// @Param kind query string false "Kind"
// @Success 200 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 502 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/orchestrator/installs [get]
func (h *Handler) handleListInstalls(c *gin.Context) {
	if !h.requireConfigured(c) {
		return
	}
	vpsID := strings.TrimSpace(c.Query("vps_id"))
	status := strings.TrimSpace(c.Query("status"))
	kind := strings.TrimSpace(c.Query("kind"))
	includeRemoved := strings.EqualFold(strings.TrimSpace(c.Query("include_removed")), "true")
	list, err := h.client.ListInstalls(c.Request.Context(), vpsID, status, kind, includeRemoved)
	if err != nil {
		writeOrchError(c, err)
		return
	}
	if list == nil {
		list = []InstallListItem{}
	}
	removals := h.loadRemovals(c.Request.Context(), vpsID, list)
	for i := range list {
		if list[i].Kind != "" && list[i].Kind != "install" {
			continue
		}
		if info, ok := removals[list[i].JobID]; ok {
			list[i].Removal = info
		}
	}
	response.Success(c, http.StatusOK, "Install list retrieved successfully", gin.H{"installs": list})
}

// loadRemovals mengambil job remove_bridge (termasuk yang sudah selesai) dan
// memetakan source_job_id install -> progres hapus terbaru untuk monitoring.
func (h *Handler) loadRemovals(ctx context.Context, vpsID string, installs []InstallListItem) map[string]*RemovalInfo {
	out := map[string]*RemovalInfo{}
	relevant := make(map[string]bool, len(installs))
	for _, it := range installs {
		if it.Kind == "" || it.Kind == "install" {
			relevant[it.JobID] = true
		}
	}
	if len(relevant) == 0 {
		return out
	}
	rmList, err := h.client.ListInstalls(ctx, vpsID, "", "remove_bridge", true)
	if err != nil {
		return out
	}
	for _, rm := range rmList {
		source := removalSourceJobID(rm)
		if source == "" {
			if raw, err := h.client.GetInstall(ctx, rm.JobID); err == nil {
				source = removalSourceFromJobRaw(raw)
			}
		}
		if source == "" || !relevant[source] {
			continue
		}
		info := &RemovalInfo{
			JobID: rm.JobID, Status: rm.Status, Error: stringVal(rm.Error),
			UpdatedAt: rm.UpdatedAt, FinishedAt: rm.FinishedAt,
		}
		if rm.Status == "succeeded" {
			// Sinkronkan registry lokal saat job hapus sudah selesai.
			_ = h.markDeploymentRemoved(ctx, source)
			_ = h.clearDeploymentAccountBridge(ctx, source)
		}
		if rm.Status != "succeeded" {
			if eventsRaw, eerr := h.client.GetInstallEvents(ctx, rm.JobID); eerr == nil {
				info.Step, info.Progress, info.Message, info.Level = lastEventProgress(eventsRaw)
			}
		}
		if rm.Status == "failed" && info.Message == "" {
			info.Message = info.Error
		}
		if prev, exists := out[source]; !exists || removalNewer(info, prev) {
			out[source] = info
		}
	}
	return out
}

func removalNewer(a, b *RemovalInfo) bool {
	at, bt := "", ""
	if a != nil && a.UpdatedAt != nil {
		at = *a.UpdatedAt
	}
	if b != nil && b.UpdatedAt != nil {
		bt = *b.UpdatedAt
	}
	return at > bt
}

func lastEventProgress(raw json.RawMessage) (step string, progress *int, message, level string) {
	var events []map[string]any
	if err := json.Unmarshal(raw, &events); err != nil {
		return "", nil, "", ""
	}
	for i := len(events) - 1; i >= 0; i-- {
		ev := events[i]
		if s, ok := ev["step"].(string); ok && s != "" {
			step = s
		}
		if v, ok := ev["progress"].(float64); ok {
			p := int(v)
			progress = &p
		}
		if s, ok := ev["message"].(string); ok && s != "" {
			message = s
		}
		if s, ok := ev["level"].(string); ok && s != "" {
			level = s
		}
		return
	}
	return "", nil, "", ""
}

func removalSourceJobID(it InstallListItem) string {
	if it.SourceJobID != nil && strings.TrimSpace(*it.SourceJobID) != "" {
		return strings.TrimSpace(*it.SourceJobID)
	}
	if it.Result != nil {
		if v, ok := it.Result["source_job_id"].(string); ok {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func stringVal(v *string) string {
	if v == nil {
		return ""
	}
	return strings.TrimSpace(*v)
}

func removeBridgeSourceJobID(raw json.RawMessage) string {
	var payload struct {
		Kind   string          `json:"kind"`
		Config json.RawMessage `json:"config"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return ""
	}
	if payload.Kind != "remove_bridge" {
		return ""
	}
	return rawField(payload.Config, "source_job_id")
}

// handleGetInstall godoc
// @Summary Get install job
// @Tags Orchestrator
// @Produce json
// @Security BearerAuth
// @Param job_id path string true "Job ID"
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 502 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/orchestrator/installs/{job_id} [get]
func (h *Handler) handleGetInstall(c *gin.Context) {
	if !h.requireConfigured(c) {
		return
	}
	jobID := strings.TrimSpace(c.Param("job_id"))
	if jobID == "" {
		response.BadRequest(c, "job_id wajib diisi")
		return
	}
	res, err := h.client.GetInstall(c.Request.Context(), jobID)
	if err != nil {
		writeOrchError(c, err)
		return
	}
	if status := rawStatus(res); status != "" {
		_ = h.updateDeploymentStatus(c.Request.Context(), jobID, status)
		if strings.EqualFold(status, "succeeded") {
			if sourceJobID := removeBridgeSourceJobID(res); sourceJobID != "" {
				_ = h.markDeploymentRemoved(c.Request.Context(), sourceJobID)
				_ = h.clearDeploymentAccountBridge(c.Request.Context(), sourceJobID)
			}
		}
	}
	response.Success(c, http.StatusOK, "Install job retrieved successfully", gin.H{"job": res})
}

// handleGetInstallEvents godoc
// @Summary Get install job events
// @Tags Orchestrator
// @Produce json
// @Security BearerAuth
// @Param job_id path string true "Job ID"
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 502 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/orchestrator/installs/{job_id}/events [get]
func (h *Handler) handleGetInstallEvents(c *gin.Context) {
	if !h.requireConfigured(c) {
		return
	}
	jobID := strings.TrimSpace(c.Param("job_id"))
	if jobID == "" {
		response.BadRequest(c, "job_id wajib diisi")
		return
	}
	res, err := h.client.GetInstallEvents(c.Request.Context(), jobID)
	if err != nil {
		writeOrchError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Install events retrieved successfully", gin.H{"events": res})
}

// handleGetInstallEnv godoc
// @Summary Get install job env
// @Tags Orchestrator
// @Produce json
// @Security BearerAuth
// @Param job_id path string true "Job ID"
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 502 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/orchestrator/installs/{job_id}/env [get]
func (h *Handler) handleGetInstallEnv(c *gin.Context) {
	if !h.requireConfigured(c) {
		return
	}
	jobID := strings.TrimSpace(c.Param("job_id"))
	if jobID == "" {
		response.BadRequest(c, "job_id wajib diisi")
		return
	}
	res, err := h.client.GetInstallEnv(c.Request.Context(), jobID)
	if err != nil {
		writeOrchError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Install env retrieved successfully", gin.H{"env": res})
}

// handleVPSPorts godoc
// @Summary List used and suggested ports on an orchestrator VPS
// @Tags Orchestrator
// @Produce json
// @Security BearerAuth
// @Param vps_id path string true "VPS ID"
// @Param mt5_account_id query string false "MT5 account ID"
// @Param reroll query bool false "Reroll suggested port"
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/admin/orchestrator/vps/{vps_id}/ports [get]
func (h *Handler) handleVPSPorts(c *gin.Context) {
	vpsID := strings.TrimSpace(c.Param("vps_id"))
	if vpsID == "" {
		response.BadRequest(c, "vps_id wajib diisi")
		return
	}
	if err := h.backfillDeploymentStatuses(c.Request.Context(), vpsID); err != nil {
		h.logger.Warn("failed to refresh deployment statuses", "error", err, "vps_id", vpsID)
	}
	used, err := h.listUsedPorts(c.Request.Context(), vpsID)
	if err != nil {
		response.InternalServerError(c, "gagal memuat daftar port VPS")
		return
	}
	syncErr := ""
	if h.configured() {
		if list, err := h.client.ListInstalls(c.Request.Context(), vpsID, "", "install", false); err != nil {
			syncErr = err.Error()
		} else {
			used = mergeUsedPorts(used, orchestratorUsedPortsFromList(list))
		}
	}
	usedMap := make(map[int]bool, len(used))
	for _, u := range used {
		usedMap[u.Port] = true
	}
	reroll, _ := strconv.ParseBool(strings.TrimSpace(c.Query("reroll")))
	preferred := 0
	if !reroll && h.bridges != nil {
		if raw := strings.TrimSpace(c.Query("mt5_account_id")); raw != "" {
			if accountID, err := uuid.Parse(raw); err == nil {
				if bridge, berr := h.bridges.Get(c.Request.Context(), accountID); berr == nil && bridge != nil {
					preferred = bridge.Port
				}
			}
		}
	}
	data := gin.H{
		"vps_id":         vpsID,
		"used_ports":     used,
		"suggested_port": suggestPort(usedMap, preferred),
		"port_range":     "10000-60000",
	}
	if syncErr != "" {
		data["orchestrator_error"] = syncErr
	}
	response.Success(c, http.StatusOK, "VPS ports retrieved successfully", data)
}

// handleInstallAccount godoc
// @Summary Install MT5 bridge for an account on a VPS
// @Tags Orchestrator
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param account_id path string true "MT5 account ID"
// @Param request body InstallAccountRequest true "Install account payload"
// @Success 202 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Failure 502 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/orchestrator/mt5-accounts/{account_id}/install [post]
func (h *Handler) handleInstallAccount(c *gin.Context) {
	if !h.requireConfigured(c) {
		return
	}
	accountID, err := uuid.Parse(strings.TrimSpace(c.Param("account_id")))
	if err != nil {
		response.BadRequest(c, "account_id tidak valid")
		return
	}
	if h.accounts == nil || h.bridges == nil {
		response.Error(c, http.StatusServiceUnavailable, "service akun/bridge tidak tersedia")
		return
	}
	var req InstallAccountRequest
	if err := decodeBody(c, &req); err != nil {
		response.BadRequest(c, "request tidak valid")
		return
	}
	req.VPSID = strings.TrimSpace(req.VPSID)
	if req.VPSID == "" {
		response.BadRequest(c, "vps_id wajib diisi")
		return
	}
	if req.BridgePort < 1 || req.BridgePort > 65535 {
		response.BadRequest(c, "bridge_port harus 1-65535")
		return
	}
	acc, password, err := h.accounts.OrchestratorAccount(c.Request.Context(), accountID)
	if err != nil {
		if errors.Is(err, mt5Service.ErrAccountNotFound) {
			response.NotFound(c, "akun MT5 tidak ditemukan")
			return
		}
		h.logger.Error("failed to load account for orchestrator install", "error", err, "account_id", accountID)
		response.InternalServerError(c, "gagal memuat akun MT5")
		return
	}
	if strings.TrimSpace(password) == "" {
		response.BadRequest(c, "password MT5 akun kosong")
		return
	}
	loginStr := strings.TrimSpace(acc.Login)
	if loginStr == "" {
		response.BadRequest(c, "login MT5 akun belum diisi")
		return
	}
	login, err := strconv.ParseInt(loginStr, 10, 64)
	if err != nil || login <= 0 {
		response.BadRequest(c, "login MT5 akun harus berupa angka")
		return
	}
	server := strings.TrimSpace(acc.Server)
	if server == "" {
		response.BadRequest(c, "server MT5 akun belum diisi")
		return
	}
	targetDir := strings.TrimSpace(req.TargetDir)
	if targetDir == "" {
		targetDir = strings.TrimSpace(req.InstallDir)
	}
	if targetDir == "" {
		targetDir = defaultAccountTargetDir(accountID)
	}
	targetDir = strings.TrimRight(targetDir, `\/`)
	bridgeDir := targetDir + `\bridge`
	terminalPath := targetDir + `\mt5\terminal64.exe`

	used, err := h.listUsedPorts(c.Request.Context(), req.VPSID)
	if err != nil {
		response.InternalServerError(c, "gagal cek port VPS")
		return
	}
	if h.configured() {
		list, err := h.client.ListInstalls(c.Request.Context(), req.VPSID, "", "install", false)
		if err != nil {
			writeOrchError(c, err)
			return
		}
		used = mergeUsedPorts(used, orchestratorUsedPortsFromList(list))
	}
	for _, u := range used {
		if u.Port == req.BridgePort {
			owner := u.AccountLabel
			if owner == "" {
				owner = u.MT5AccountID
			}
			if owner == "" {
				owner = "deployment lain"
			}
			response.Conflict(c, fmt.Sprintf("port %d sudah dipakai di VPS %s oleh %s (job %s)", req.BridgePort, req.VPSID, owner, u.JobID))
			return
		}
	}

	vpsHost := ""
	if vps, verr := h.client.GetVPS(c.Request.Context(), req.VPSID); verr == nil && vps != nil {
		if vps.IPAddress != nil && strings.TrimSpace(*vps.IPAddress) != "" {
			vpsHost = strings.TrimSpace(*vps.IPAddress)
		} else if vps.LastIP != nil && strings.TrimSpace(*vps.LastIP) != "" {
			vpsHost = strings.TrimSpace(*vps.LastIP)
		}
	}
	if vpsHost == "" {
		response.BadRequest(c, "VPS belum punya ip_address/last_ip; isi IP VPS di orkestrator terlebih dahulu")
		return
	}

	bridge, apiKey, err := h.bridges.EnsureDeploymentBridge(c.Request.Context(), accountID, vpsHost, req.BridgePort, terminalPath)
	if err != nil {
		switch {
		case errors.Is(err, mt5Service.ErrHostPortTaken):
			response.Conflict(c, fmt.Sprintf("host %s port %d sudah dipakai bridge akun lain", vpsHost, req.BridgePort))
		case errors.Is(err, mt5Service.ErrAccountNotFound):
			response.NotFound(c, "akun MT5 tidak ditemukan")
		case errors.Is(err, mt5Service.ErrHostRequired),
			errors.Is(err, mt5Service.ErrHostInvalid),
			errors.Is(err, mt5Service.ErrHostTooLong),
			errors.Is(err, mt5Service.ErrPortInvalid):
			response.BadRequest(c, err.Error())
		default:
			h.logger.Error("failed to prepare bridge for deployment", "error", err, "account_id", accountID)
			response.InternalServerError(c, "gagal menyiapkan konfigurasi bridge")
		}
		return
	}

	reservationID, err := h.reserveDeployment(c.Request.Context(), accountID, req.VPSID, bridgeDir, req.BridgePort)
	if err != nil {
		if errors.Is(err, ErrPortInUse) {
			response.Conflict(c, fmt.Sprintf("port %d sudah dipakai di VPS %s", req.BridgePort, req.VPSID))
			return
		}
		response.InternalServerError(c, "gagal mencatat alokasi port")
		return
	}

	bridgeCfg := &BridgeConfig{Host: "0.0.0.0", Port: req.BridgePort, Mode: "production", APIKey: apiKey}
	magic := bridge.DefaultMagic
	if magic == 0 {
		magic = 20260101
	}
	deviation := bridge.DefaultDeviationPoints
	if deviation == 0 {
		deviation = 20
	}
	comment := strings.TrimSpace(bridge.DefaultComment)
	if comment == "" {
		comment = "mt5bridge"
	}
	bridgeCfg.ExtraEnv = map[string]string{
		"MT5_DEFAULT_MAGIC":            fmt.Sprintf("%d", magic),
		"MT5_DEFAULT_DEVIATION_POINTS": fmt.Sprintf("%d", deviation),
		"MT5_DEFAULT_COMMENT":          comment,
	}
	telegramToken, webhookSecret, err := h.bridges.NotifySecrets(c.Request.Context(), accountID)
	if err != nil {
		h.releaseDeployment(c.Request.Context(), reservationID)
		h.logger.Error("failed to decrypt bridge notify secrets", "error", err, "account_id", accountID)
		response.InternalServerError(c, "gagal menyiapkan konfigurasi notifikasi bridge")
		return
	}
	notifyEnabled := bridge.NotifyEnabled
	notifyCfg := &NotifyConfig{Enabled: &notifyEnabled}
	if bridge.NotifyWebhookURL != nil {
		notifyCfg.WebhookURL = strings.TrimSpace(*bridge.NotifyWebhookURL)
	}
	if bridge.NotifyTelegramChatID != nil {
		notifyCfg.TelegramChatID = strings.TrimSpace(*bridge.NotifyTelegramChatID)
	}
	notifyCfg.TelegramToken = strings.TrimSpace(telegramToken)
	notifyCfg.WebhookSecret = strings.TrimSpace(webhookSecret)
	bridgeCfg.Notify = notifyCfg
	installReq := InstallRequest{
		VPSID:  req.VPSID,
		Bridge: bridgeCfg,
		MT5: &MT5Config{
			TargetDir:    targetDir,
			TerminalPath: terminalPath,
			Login:        &login,
			Password:     password,
			Server:       server,
		},
	}
	res, err := h.client.CreateInstall(c.Request.Context(), installReq)
	if err != nil {
		h.releaseDeployment(c.Request.Context(), reservationID)
		writeOrchError(c, err)
		return
	}
	jobID := rawField(res, "job_id")
	if jobID == "" {
		jobID = rawField(res, "id")
	}
	status := rawStatus(res)
	if status == "" {
		status = "queued"
	}
	deployment, err := h.confirmDeployment(c.Request.Context(), reservationID, jobID, status)
	if err != nil {
		response.InternalServerError(c, "job dibuat di orkestrator tetapi gagal dicatat")
		return
	}
	h.logger.Info(
		"orchestrator install queued",
		"account_id", accountID,
		"vps_id", req.VPSID,
		"bridge_port", req.BridgePort,
		"job_id", jobID,
	)
	response.Success(c, http.StatusAccepted, "Install job created successfully", gin.H{
		"job":                 res,
		"job_id":              jobID,
		"deployment":          deployment,
		"target_dir":          targetDir,
		"install_dir":         bridgeDir,
		"terminal_path":       terminalPath,
		"account_mt5_port":    req.BridgePort,
		"account_bridge_host": vpsHost,
		"bridge_id":           bridge.ID,
	})
}

func defaultAccountTargetDir(accountID uuid.UUID) string {
	short := accountID.String()
	if len(short) > 8 {
		short = short[:8]
	}
	return `C:\mt5\acc-` + short
}

func suggestPort(used map[int]bool, preferred int) int {
	if preferred >= 1 && preferred <= 65535 && !used[preferred] {
		return preferred
	}
	const minPort, maxPort = 10000, 60000
	span := maxPort - minPort + 1
	for i := 0; i < 100; i++ {
		n, err := crand.Int(crand.Reader, big.NewInt(int64(span)))
		if err != nil {
			break
		}
		port := minPort + int(n.Int64())
		if !used[port] {
			return port
		}
	}
	for p := minPort; p <= maxPort; p++ {
		if !used[p] {
			return p
		}
	}
	return 0
}

func rawStatus(raw json.RawMessage) string {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return ""
	}
	for _, key := range []string{"status", "state", "phase"} {
		if v, ok := m[key].(string); ok {
			if s := strings.ToLower(strings.TrimSpace(v)); s != "" {
				return s
			}
		}
	}
	return ""
}

// handleManifest godoc
// @Summary Get artifacts manifest
// @Tags Orchestrator
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 502 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/orchestrator/artifacts/manifest [get]
func (h *Handler) handleManifest(c *gin.Context) {
	if !h.requireConfigured(c) {
		return
	}
	res, err := h.client.GetManifest(c.Request.Context())
	if err != nil {
		writeOrchError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Artifacts manifest retrieved successfully", gin.H{"manifest": res})
}

// handleBuildArtifacts godoc
// @Summary Trigger artifacts build
// @Tags Orchestrator
// @Produce json
// @Security BearerAuth
// @Param force query bool false "Force rebuild"
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 502 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/orchestrator/artifacts/build [post]
func (h *Handler) handleBuildArtifacts(c *gin.Context) {
	if !h.requireConfigured(c) {
		return
	}
	force := false
	if raw := strings.TrimSpace(c.Query("force")); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			response.BadRequest(c, "force harus boolean")
			return
		}
		force = parsed
	}
	res, err := h.client.BuildArtifacts(c.Request.Context(), force)
	if err != nil {
		writeOrchError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Artifacts build triggered successfully", gin.H{"result": res})
}

func rawBool(raw json.RawMessage, key string) bool {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return false
	}
	v, _ := m[key].(bool)
	return v
}

func rawField(raw json.RawMessage, key string) string {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return ""
	}
	if v, ok := m[key].(string); ok {
		return strings.TrimSpace(v)
	}
	return ""
}

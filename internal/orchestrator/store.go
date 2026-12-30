package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

var ErrPortInUse = errors.New("port sudah dipakai di VPS ini")

// UsedPort adalah satu port yang tercatat terpakai pada sebuah VPS.
type UsedPort struct {
	Port         int       `json:"port"`
	MT5AccountID string    `json:"mt5_account_id,omitempty"`
	AccountLabel string    `json:"account_label,omitempty"`
	JobID        string    `json:"job_id,omitempty"`
	Status       string    `json:"status"`
	InstallDir   string    `json:"install_dir,omitempty"`
	Source       string    `json:"source,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

// Deployment adalah hasil alokasi port/pemasangan MT5+bridge lewat aplikasi.
type Deployment struct {
	ID           string    `json:"id"`
	MT5AccountID string    `json:"mt5_account_id,omitempty"`
	VPSID        string    `json:"vps_id"`
	JobID        string    `json:"job_id,omitempty"`
	InstallDir   string    `json:"install_dir"`
	BridgePort   int       `json:"bridge_port"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

func (h *Handler) listUsedPorts(ctx context.Context, vpsID string) ([]UsedPort, error) {
	if h.db == nil {
		return []UsedPort{}, nil
	}
	rows, err := h.db.Query(ctx, `
		SELECT d.bridge_port, COALESCE(d.mt5_account_id::text, ''), COALESCE(a.name, ''),
		       COALESCE(d.job_id, ''), d.status, COALESCE(d.install_dir, ''), d.created_at
		FROM orchestrator_deployments d
		LEFT JOIN metatrader_accounts a ON a.id = d.mt5_account_id
		WHERE d.vps_id = $1 AND d.status NOT IN ('failed', 'cancelled')
		ORDER BY d.bridge_port ASC`, vpsID)
	if err != nil {
		return nil, fmt.Errorf("list used ports: %w", err)
	}
	defer rows.Close()
	out := make([]UsedPort, 0)
	for rows.Next() {
		var u UsedPort
		if err := rows.Scan(&u.Port, &u.MT5AccountID, &u.AccountLabel, &u.JobID, &u.Status, &u.InstallDir, &u.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan used port: %w", err)
		}
		out = append(out, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate used ports: %w", err)
	}
	return out, nil
}

func (h *Handler) reserveDeployment(ctx context.Context, accountID uuid.UUID, vpsID, installDir string, port int) (uuid.UUID, error) {
	if h.db == nil {
		return uuid.Nil, nil
	}
	var id uuid.UUID
	err := h.db.QueryRow(ctx, `
		INSERT INTO orchestrator_deployments (mt5_account_id, vps_id, install_dir, bridge_port, status)
		VALUES ($1, $2, $3, $4, 'starting')
		RETURNING id`, accountID, vpsID, installDir, port).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return uuid.Nil, ErrPortInUse
		}
		return uuid.Nil, fmt.Errorf("reserve deployment: %w", err)
	}
	return id, nil
}

func (h *Handler) confirmDeployment(ctx context.Context, id uuid.UUID, jobID, status string) (*Deployment, error) {
	if h.db == nil || id == uuid.Nil {
		return nil, nil
	}
	if status == "" {
		status = "queued"
	}
	var jobArg any
	if jobID != "" {
		jobArg = jobID
	}
	var d Deployment
	err := h.db.QueryRow(ctx, `
		UPDATE orchestrator_deployments
		SET job_id = $2, status = $3, updated_at = now()
		WHERE id = $1
		RETURNING id::text, COALESCE(mt5_account_id::text, ''), vps_id, COALESCE(job_id, ''),
		          install_dir, bridge_port, status, created_at`,
		id, jobArg, status).Scan(
		&d.ID, &d.MT5AccountID, &d.VPSID, &d.JobID, &d.InstallDir, &d.BridgePort, &d.Status, &d.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("confirm deployment: %w", err)
	}
	return &d, nil
}

func (h *Handler) releaseDeployment(ctx context.Context, id uuid.UUID) {
	if h.db == nil || id == uuid.Nil {
		return
	}
	_, _ = h.db.Exec(ctx, `DELETE FROM orchestrator_deployments WHERE id = $1 AND status = 'starting'`, id)
}

func (h *Handler) updateDeploymentStatus(ctx context.Context, jobID, status string) error {
	if h.db == nil || jobID == "" || status == "" {
		return nil
	}
	_, err := h.db.Exec(ctx, `
		UPDATE orchestrator_deployments SET status = $2, updated_at = now() WHERE job_id = $1`, jobID, status)
	return err
}

// deleteDeploymentsForVPS membersihkan registry deployment lokal setelah VPS
// dihapus dari daftar orkestrator.
func (h *Handler) deleteDeploymentsForVPS(ctx context.Context, vpsID string) error {
	if h.db == nil || strings.TrimSpace(vpsID) == "" {
		return nil
	}
	_, err := h.db.Exec(ctx, `DELETE FROM orchestrator_deployments WHERE vps_id = $1`, vpsID)
	return err
}

// markDeploymentRemoved melepas registry deployment lokal untuk source job
// install yang bridge-nya sudah/sedang dihapus lewat job remove_bridge.
func (h *Handler) markDeploymentRemoved(ctx context.Context, sourceJobID string) error {
	if h.db == nil || strings.TrimSpace(sourceJobID) == "" {
		return nil
	}
	_, err := h.db.Exec(ctx, `
		UPDATE orchestrator_deployments SET status = 'cancelled', updated_at = now()
		WHERE job_id = $1 AND status NOT IN ('failed', 'cancelled')`, sourceJobID)
	return err
}

// clearDeploymentAccountBridge menghapus konfigurasi bridge akun MT5 yang
// terkait job install sumber setelah penghapusan paksa (tanpa agent).
func (h *Handler) clearDeploymentAccountBridge(ctx context.Context, sourceJobID string) error {
	if h.db == nil || strings.TrimSpace(sourceJobID) == "" {
		return nil
	}
	rows, err := h.db.Query(ctx, `
		SELECT DISTINCT mt5_account_id FROM orchestrator_deployments
		WHERE job_id = $1 AND mt5_account_id IS NOT NULL`, sourceJobID)
	if err != nil {
		return err
	}
	var accountIDs []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		accountIDs = append(accountIDs, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, accountID := range accountIDs {
		if h.bridges != nil {
			_ = h.bridges.Delete(ctx, accountID)
		}
	}
	return nil
}

// latestDeployment mencari job_id dan install_dir deployment terakhir akun
// pada VPS tertentu, dipakai saat upload .env tanpa install_dir eksplisit.
func (h *Handler) latestDeployment(ctx context.Context, vpsID string, accountID uuid.UUID) (jobID, installDir string, err error) {
	if h.db == nil {
		return "", "", nil
	}
	err = h.db.QueryRow(ctx, `
		SELECT COALESCE(job_id, ''), COALESCE(install_dir, '')
		FROM orchestrator_deployments
		WHERE vps_id = $1 AND mt5_account_id = $2
		ORDER BY created_at DESC
		LIMIT 1`, vpsID, accountID).Scan(&jobID, &installDir)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return "", "", err
		}
		return "", "", nil
	}
	return jobID, installDir, nil
}

func (h *Handler) backfillDeploymentStatuses(ctx context.Context, vpsID string) error {
	if h.db == nil || h.client == nil || !h.client.Configured() {
		return nil
	}
	rows, err := h.db.Query(ctx, `
		SELECT job_id
		FROM orchestrator_deployments
		WHERE vps_id = $1
		  AND job_id IS NOT NULL AND job_id <> ''
		  AND status NOT IN ('failed', 'cancelled', 'succeeded')
		ORDER BY created_at DESC
		LIMIT 50`, vpsID)
	if err != nil {
		return fmt.Errorf("list deployment jobs: %w", err)
	}
	var jobIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		jobIDs = append(jobIDs, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, jobID := range jobIDs {
		res, err := h.client.GetInstall(ctx, jobID)
		if err != nil {
			continue
		}
		if status := rawStatus(res); status != "" {
			_ = h.updateDeploymentStatus(ctx, jobID, status)
		}
	}
	return nil
}

func orchestratorUsedPortsFromList(list []InstallListItem) []UsedPort {
	out := make([]UsedPort, 0)
	for _, it := range list {
		if it.Kind != "" && it.Kind != "install" {
			continue
		}
		status := strings.ToLower(strings.TrimSpace(it.Status))
		if status == "failed" || status == "cancelled" {
			continue
		}
		if it.BridgePort == nil || *it.BridgePort <= 0 {
			continue
		}
		label := ""
		if it.MT5Login != nil {
			label = fmt.Sprintf("MT5 %d", *it.MT5Login)
		}
		if it.MT5Server != nil && strings.TrimSpace(*it.MT5Server) != "" {
			if label != "" {
				label += " (" + strings.TrimSpace(*it.MT5Server) + ")"
			} else {
				label = strings.TrimSpace(*it.MT5Server)
			}
		}
		if label == "" && it.VPSName != nil {
			label = *it.VPSName
		}
		var created time.Time
		if it.CreatedAt != nil {
			if t, err := time.Parse(time.RFC3339, *it.CreatedAt); err == nil {
				created = t
			}
		}
		installDir := ""
		if it.InstallDir != nil {
			installDir = *it.InstallDir
		}
		out = append(out, UsedPort{
			Port: *it.BridgePort, AccountLabel: label, JobID: it.JobID,
			Status: it.Status, InstallDir: installDir, Source: "orchestrator", CreatedAt: created,
		})
	}
	return out
}

func mergeUsedPorts(local, remote []UsedPort) []UsedPort {
	seen := make(map[int]bool, len(local)+len(remote))
	out := make([]UsedPort, 0, len(local)+len(remote))
	for _, u := range local {
		if seen[u.Port] {
			continue
		}
		seen[u.Port] = true
		if u.Source == "" {
			u.Source = "local"
		}
		out = append(out, u)
	}
	for _, u := range remote {
		if seen[u.Port] {
			continue
		}
		seen[u.Port] = true
		out = append(out, u)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Port < out[j].Port })
	return out
}

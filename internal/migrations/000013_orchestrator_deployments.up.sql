CREATE TABLE orchestrator_deployments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    mt5_account_id UUID NULL REFERENCES metatrader_accounts(id) ON DELETE SET NULL,
    vps_id TEXT NOT NULL,
    job_id TEXT,
    install_dir TEXT NOT NULL DEFAULT '',
    bridge_port INTEGER NOT NULL CHECK (bridge_port BETWEEN 1 AND 65535),
    status TEXT NOT NULL DEFAULT 'queued',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX orchestrator_deployments_vps_idx
    ON orchestrator_deployments (vps_id, bridge_port);

CREATE INDEX orchestrator_deployments_job_idx
    ON orchestrator_deployments (job_id)
    WHERE job_id IS NOT NULL AND job_id <> '';

CREATE UNIQUE INDEX orchestrator_deployments_active_port_uq
    ON orchestrator_deployments (vps_id, bridge_port)
    WHERE status NOT IN ('failed', 'cancelled');

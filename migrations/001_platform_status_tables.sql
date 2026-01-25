-- Platform Status Tracking Tables for Infrastructure Service
-- Run this migration in Supabase SQL Editor

-- Table: platform_status
-- Tracks the overall status of platform creation/updates
CREATE TABLE IF NOT EXISTS platform_status (
    id UUID DEFAULT gen_random_uuid() PRIMARY KEY,
    platform_name VARCHAR(255) NOT NULL UNIQUE,
    platform_id VARCHAR(255) NOT NULL,
    overall_status VARCHAR(50) NOT NULL DEFAULT 'pending',
    created_by VARCHAR(255),
    
    -- GitOps Push Status
    gitops_push_status VARCHAR(50) DEFAULT 'pending',
    gitops_push_message TEXT,
    gitops_push_at TIMESTAMPTZ,
    
    -- ArgoCD Sync Status
    argocd_sync_status VARCHAR(50) DEFAULT 'pending',
    argocd_sync_message TEXT,
    argocd_sync_at TIMESTAMPTZ,
    argocd_app_name VARCHAR(255),
    
    -- Crossplane Status
    crossplane_status VARCHAR(50) DEFAULT 'pending',
    crossplane_message TEXT,
    crossplane_ready_at TIMESTAMPTZ,
    
    -- Cluster Status
    cluster_status VARCHAR(50) DEFAULT 'pending',
    cluster_message TEXT,
    cluster_endpoint VARCHAR(500),
    cluster_ready_at TIMESTAMPTZ,
    
    -- Platform Configuration Snapshot
    cloud_provider VARCHAR(50),
    region VARCHAR(100),
    cluster_name VARCHAR(255),
    envs JSONB DEFAULT '[]'::jsonb,
    
    -- Timestamps
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    completed_at TIMESTAMPTZ
);

-- Table: platform_status_events
-- Audit log of all status changes/events for a platform
CREATE TABLE IF NOT EXISTS platform_status_events (
    id UUID DEFAULT gen_random_uuid() PRIMARY KEY,
    platform_name VARCHAR(255) NOT NULL,
    event_type VARCHAR(50) NOT NULL,
    status VARCHAR(50) NOT NULL,
    message TEXT,
    details TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    
    -- Foreign key reference
    CONSTRAINT fk_platform_status
        FOREIGN KEY (platform_name)
        REFERENCES platform_status(platform_name)
        ON DELETE CASCADE
);

-- Indexes for faster queries
CREATE INDEX IF NOT EXISTS idx_platform_status_name ON platform_status(platform_name);
CREATE INDEX IF NOT EXISTS idx_platform_status_overall ON platform_status(overall_status);
CREATE INDEX IF NOT EXISTS idx_platform_status_created ON platform_status(created_at DESC);

CREATE INDEX IF NOT EXISTS idx_platform_events_name ON platform_status_events(platform_name);
CREATE INDEX IF NOT EXISTS idx_platform_events_type ON platform_status_events(event_type);
CREATE INDEX IF NOT EXISTS idx_platform_events_created ON platform_status_events(created_at ASC);

-- Enable Row Level Security (optional, for multi-tenant scenarios)
-- ALTER TABLE platform_status ENABLE ROW LEVEL SECURITY;
-- ALTER TABLE platform_status_events ENABLE ROW LEVEL SECURITY;

-- Trigger to auto-update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

DROP TRIGGER IF EXISTS update_platform_status_updated_at ON platform_status;
CREATE TRIGGER update_platform_status_updated_at
    BEFORE UPDATE ON platform_status
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comments for documentation
COMMENT ON TABLE platform_status IS 'Tracks the overall status of infrastructure platform provisioning';
COMMENT ON TABLE platform_status_events IS 'Audit log of all events during platform provisioning';

COMMENT ON COLUMN platform_status.overall_status IS 'Overall status: pending, in_progress, completed, failed';
COMMENT ON COLUMN platform_status.gitops_push_status IS 'GitOps push status: pending, pushing, completed, failed';
COMMENT ON COLUMN platform_status.argocd_sync_status IS 'ArgoCD sync status: pending, syncing, synced, failed, unknown';
COMMENT ON COLUMN platform_status.crossplane_status IS 'Crossplane status: pending, provisioning, ready, failed';
COMMENT ON COLUMN platform_status.cluster_status IS 'Cluster status: pending, creating, active, failed';
COMMENT ON COLUMN platform_status_events.event_type IS 'Event type: gitops_push, argocd_sync, crossplane_update, cluster_status, error';

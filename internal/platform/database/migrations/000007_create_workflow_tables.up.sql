CREATE TABLE IF NOT EXISTS approvals (
    id UUID PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES organizations (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    reference_type VARCHAR(50) NOT NULL,
    reference_id UUID NOT NULL,
    requested_by UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    approved_by UUID REFERENCES users (id) ON UPDATE CASCADE ON DELETE SET NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'pending',
    requested_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    approved_at TIMESTAMPTZ,
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT chk_approvals_status CHECK (status IN ('pending', 'approved', 'rejected', 'cancelled')),
    CONSTRAINT chk_approvals_approved_by CHECK (status <> 'approved' OR approved_by IS NOT NULL)
);

CREATE INDEX IF NOT EXISTS idx_approvals_organization_id
    ON approvals (organization_id);

CREATE INDEX IF NOT EXISTS idx_approvals_reference
    ON approvals (reference_type, reference_id);

CREATE INDEX IF NOT EXISTS idx_approvals_requested_by
    ON approvals (requested_by);

CREATE INDEX IF NOT EXISTS idx_approvals_approved_by
    ON approvals (approved_by);

CREATE INDEX IF NOT EXISTS idx_approvals_status
    ON approvals (status);

CREATE INDEX IF NOT EXISTS idx_approvals_requested_at
    ON approvals (requested_at);

CREATE INDEX IF NOT EXISTS idx_approvals_deleted_at
    ON approvals (deleted_at);

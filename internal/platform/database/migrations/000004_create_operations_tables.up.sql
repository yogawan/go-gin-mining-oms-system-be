CREATE TABLE IF NOT EXISTS productions (
    id UUID PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES organizations (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    branch_id UUID NOT NULL,
    production_number VARCHAR(50) NOT NULL,
    product_id UUID NOT NULL,
    production_date DATE NOT NULL,
    target_quantity NUMERIC(18, 4) NOT NULL,
    actual_quantity NUMERIC(18, 4) NOT NULL DEFAULT 0,
    unit VARCHAR(30) NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'planned',
    notes TEXT NOT NULL DEFAULT '',
    created_by UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_productions_org_branch FOREIGN KEY (organization_id, branch_id)
        REFERENCES branches (organization_id, id) ON UPDATE CASCADE ON DELETE RESTRICT,
    CONSTRAINT fk_productions_org_product FOREIGN KEY (organization_id, product_id)
        REFERENCES products (organization_id, id) ON UPDATE CASCADE ON DELETE RESTRICT,
    CONSTRAINT chk_productions_status CHECK (status IN ('planned', 'in_progress', 'completed', 'cancelled')),
    CONSTRAINT chk_productions_target_positive CHECK (target_quantity > 0),
    CONSTRAINT chk_productions_actual_non_negative CHECK (actual_quantity >= 0)
);

CREATE INDEX IF NOT EXISTS idx_productions_organization_id
    ON productions (organization_id);

CREATE INDEX IF NOT EXISTS idx_productions_branch_id
    ON productions (branch_id);

CREATE INDEX IF NOT EXISTS idx_productions_product_id
    ON productions (product_id);

CREATE INDEX IF NOT EXISTS idx_productions_date
    ON productions (production_date);

CREATE INDEX IF NOT EXISTS idx_productions_status
    ON productions (status);

CREATE INDEX IF NOT EXISTS idx_productions_created_by
    ON productions (created_by);

CREATE UNIQUE INDEX IF NOT EXISTS idx_productions_org_number
    ON productions (organization_id, production_number)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_productions_deleted_at
    ON productions (deleted_at);

CREATE TABLE IF NOT EXISTS expenses (
    id UUID PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES organizations (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    branch_id UUID NOT NULL,
    expense_number VARCHAR(50) NOT NULL,
    category VARCHAR(100) NOT NULL,
    amount BIGINT NOT NULL,
    expense_date DATE NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    status VARCHAR(30) NOT NULL DEFAULT 'pending',
    created_by UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_expenses_org_branch FOREIGN KEY (organization_id, branch_id)
        REFERENCES branches (organization_id, id) ON UPDATE CASCADE ON DELETE RESTRICT,
    CONSTRAINT chk_expenses_status CHECK (status IN ('draft', 'pending', 'approved', 'rejected', 'paid', 'cancelled')),
    CONSTRAINT chk_expenses_amount_positive CHECK (amount > 0)
);

CREATE INDEX IF NOT EXISTS idx_expenses_organization_id
    ON expenses (organization_id);

CREATE INDEX IF NOT EXISTS idx_expenses_branch_id
    ON expenses (branch_id);

CREATE INDEX IF NOT EXISTS idx_expenses_category
    ON expenses (category);

CREATE INDEX IF NOT EXISTS idx_expenses_date
    ON expenses (expense_date);

CREATE INDEX IF NOT EXISTS idx_expenses_status
    ON expenses (status);

CREATE INDEX IF NOT EXISTS idx_expenses_created_by
    ON expenses (created_by);

CREATE UNIQUE INDEX IF NOT EXISTS idx_expenses_org_number
    ON expenses (organization_id, expense_number)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_expenses_deleted_at
    ON expenses (deleted_at);

CREATE TABLE IF NOT EXISTS revenues (
    id UUID PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES organizations (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    branch_id UUID NOT NULL,
    revenue_number VARCHAR(50) NOT NULL,
    category VARCHAR(100) NOT NULL,
    amount BIGINT NOT NULL,
    revenue_date DATE NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    status VARCHAR(30) NOT NULL DEFAULT 'pending',
    created_by UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_revenues_org_branch FOREIGN KEY (organization_id, branch_id)
        REFERENCES branches (organization_id, id) ON UPDATE CASCADE ON DELETE RESTRICT,
    CONSTRAINT chk_revenues_status CHECK (status IN ('draft', 'pending', 'confirmed', 'rejected', 'cancelled')),
    CONSTRAINT chk_revenues_amount_positive CHECK (amount > 0)
);

CREATE INDEX IF NOT EXISTS idx_revenues_organization_id
    ON revenues (organization_id);

CREATE INDEX IF NOT EXISTS idx_revenues_branch_id
    ON revenues (branch_id);

CREATE INDEX IF NOT EXISTS idx_revenues_category
    ON revenues (category);

CREATE INDEX IF NOT EXISTS idx_revenues_date
    ON revenues (revenue_date);

CREATE INDEX IF NOT EXISTS idx_revenues_status
    ON revenues (status);

CREATE INDEX IF NOT EXISTS idx_revenues_created_by
    ON revenues (created_by);

CREATE UNIQUE INDEX IF NOT EXISTS idx_revenues_org_number
    ON revenues (organization_id, revenue_number)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_revenues_deleted_at
    ON revenues (deleted_at);

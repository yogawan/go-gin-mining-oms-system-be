CREATE TABLE IF NOT EXISTS equipments (
    id UUID PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES organizations (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    branch_id UUID NOT NULL,
    code VARCHAR(50) NOT NULL,
    name VARCHAR(150) NOT NULL,
    category VARCHAR(100) NOT NULL DEFAULT '',
    brand VARCHAR(100) NOT NULL DEFAULT '',
    model VARCHAR(100) NOT NULL DEFAULT '',
    serial_number VARCHAR(100) NOT NULL DEFAULT '',
    purchase_date DATE,
    purchase_price BIGINT NOT NULL DEFAULT 0,
    status VARCHAR(30) NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT uq_equipments_org_id UNIQUE (organization_id, id),
    CONSTRAINT fk_equipments_org_branch FOREIGN KEY (organization_id, branch_id)
        REFERENCES branches (organization_id, id) ON UPDATE CASCADE ON DELETE RESTRICT,
    CONSTRAINT chk_equipments_status CHECK (status IN ('active', 'maintenance', 'inactive', 'retired')),
    CONSTRAINT chk_equipments_purchase_price_non_negative CHECK (purchase_price >= 0)
);

CREATE INDEX IF NOT EXISTS idx_equipments_organization_id
    ON equipments (organization_id);

CREATE INDEX IF NOT EXISTS idx_equipments_branch_id
    ON equipments (branch_id);

CREATE INDEX IF NOT EXISTS idx_equipments_category
    ON equipments (category);

CREATE INDEX IF NOT EXISTS idx_equipments_status
    ON equipments (status);

CREATE UNIQUE INDEX IF NOT EXISTS idx_equipments_org_code
    ON equipments (organization_id, code)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_equipments_deleted_at
    ON equipments (deleted_at);

CREATE TABLE IF NOT EXISTS maintenances (
    id UUID PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES organizations (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    equipment_id UUID NOT NULL,
    maintenance_number VARCHAR(50) NOT NULL,
    maintenance_type VARCHAR(30) NOT NULL,
    scheduled_date DATE NOT NULL,
    completed_date DATE,
    cost BIGINT NOT NULL DEFAULT 0,
    status VARCHAR(30) NOT NULL DEFAULT 'scheduled',
    description TEXT NOT NULL DEFAULT '',
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_maintenances_org_equipment FOREIGN KEY (organization_id, equipment_id)
        REFERENCES equipments (organization_id, id) ON UPDATE CASCADE ON DELETE RESTRICT,
    CONSTRAINT chk_maintenances_type CHECK (maintenance_type IN ('preventive', 'corrective', 'inspection', 'emergency')),
    CONSTRAINT chk_maintenances_status CHECK (status IN ('scheduled', 'in_progress', 'completed', 'cancelled')),
    CONSTRAINT chk_maintenances_cost_non_negative CHECK (cost >= 0)
);

CREATE INDEX IF NOT EXISTS idx_maintenances_organization_id
    ON maintenances (organization_id);

CREATE INDEX IF NOT EXISTS idx_maintenances_equipment_id
    ON maintenances (equipment_id);

CREATE INDEX IF NOT EXISTS idx_maintenances_type
    ON maintenances (maintenance_type);

CREATE INDEX IF NOT EXISTS idx_maintenances_scheduled_date
    ON maintenances (scheduled_date);

CREATE INDEX IF NOT EXISTS idx_maintenances_status
    ON maintenances (status);

CREATE UNIQUE INDEX IF NOT EXISTS idx_maintenances_org_number
    ON maintenances (organization_id, maintenance_number)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_maintenances_deleted_at
    ON maintenances (deleted_at);

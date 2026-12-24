CREATE TABLE IF NOT EXISTS warehouses (
    id UUID PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES organizations (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    branch_id UUID NOT NULL,
    code VARCHAR(50) NOT NULL,
    name VARCHAR(150) NOT NULL,
    location VARCHAR(255) NOT NULL DEFAULT '',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT uq_warehouses_org_id UNIQUE (organization_id, id),
    CONSTRAINT fk_warehouses_org_branch FOREIGN KEY (organization_id, branch_id)
        REFERENCES branches (organization_id, id) ON UPDATE CASCADE ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS idx_warehouses_organization_id
    ON warehouses (organization_id);

CREATE INDEX IF NOT EXISTS idx_warehouses_branch_id
    ON warehouses (branch_id);

CREATE UNIQUE INDEX IF NOT EXISTS idx_warehouses_org_code
    ON warehouses (organization_id, code)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_warehouses_deleted_at
    ON warehouses (deleted_at);

CREATE TABLE IF NOT EXISTS products (
    id UUID PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES organizations (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    code VARCHAR(50) NOT NULL,
    name VARCHAR(150) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    category VARCHAR(100) NOT NULL DEFAULT '',
    unit VARCHAR(30) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT uq_products_org_id UNIQUE (organization_id, id)
);

CREATE INDEX IF NOT EXISTS idx_products_organization_id
    ON products (organization_id);

CREATE INDEX IF NOT EXISTS idx_products_category
    ON products (category);

CREATE UNIQUE INDEX IF NOT EXISTS idx_products_org_code
    ON products (organization_id, code)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_products_deleted_at
    ON products (deleted_at);

CREATE TABLE IF NOT EXISTS stock_balances (
    id UUID PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES organizations (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    warehouse_id UUID NOT NULL,
    product_id UUID NOT NULL,
    quantity NUMERIC(18, 4) NOT NULL DEFAULT 0,
    reserved_quantity NUMERIC(18, 4) NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_stock_balances_org_warehouse FOREIGN KEY (organization_id, warehouse_id)
        REFERENCES warehouses (organization_id, id) ON UPDATE CASCADE ON DELETE RESTRICT,
    CONSTRAINT fk_stock_balances_org_product FOREIGN KEY (organization_id, product_id)
        REFERENCES products (organization_id, id) ON UPDATE CASCADE ON DELETE RESTRICT,
    CONSTRAINT chk_stock_balances_quantity_non_negative CHECK (quantity >= 0),
    CONSTRAINT chk_stock_balances_reserved_non_negative CHECK (reserved_quantity >= 0),
    CONSTRAINT chk_stock_balances_reserved_lte_quantity CHECK (reserved_quantity <= quantity)
);

CREATE INDEX IF NOT EXISTS idx_stock_balances_organization_id
    ON stock_balances (organization_id);

CREATE INDEX IF NOT EXISTS idx_stock_balances_warehouse_id
    ON stock_balances (warehouse_id);

CREATE INDEX IF NOT EXISTS idx_stock_balances_product_id
    ON stock_balances (product_id);

CREATE UNIQUE INDEX IF NOT EXISTS idx_stock_balances_warehouse_product
    ON stock_balances (warehouse_id, product_id)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_stock_balances_deleted_at
    ON stock_balances (deleted_at);

CREATE TABLE IF NOT EXISTS stock_movements (
    id UUID PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES organizations (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    warehouse_id UUID NOT NULL,
    product_id UUID NOT NULL,
    movement_type VARCHAR(30) NOT NULL,
    quantity NUMERIC(18, 4) NOT NULL,
    reference_type VARCHAR(50) NOT NULL DEFAULT '',
    reference_id UUID,
    notes TEXT NOT NULL DEFAULT '',
    created_by UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_stock_movements_org_warehouse FOREIGN KEY (organization_id, warehouse_id)
        REFERENCES warehouses (organization_id, id) ON UPDATE CASCADE ON DELETE RESTRICT,
    CONSTRAINT fk_stock_movements_org_product FOREIGN KEY (organization_id, product_id)
        REFERENCES products (organization_id, id) ON UPDATE CASCADE ON DELETE RESTRICT,
    CONSTRAINT chk_stock_movements_type CHECK (movement_type IN ('in', 'out', 'adjustment', 'transfer_in', 'transfer_out', 'reserve', 'release')),
    CONSTRAINT chk_stock_movements_quantity_nonzero CHECK (quantity <> 0 AND (movement_type = 'adjustment' OR quantity > 0))
);

CREATE INDEX IF NOT EXISTS idx_stock_movements_organization_id
    ON stock_movements (organization_id);

CREATE INDEX IF NOT EXISTS idx_stock_movements_warehouse_id
    ON stock_movements (warehouse_id);

CREATE INDEX IF NOT EXISTS idx_stock_movements_product_id
    ON stock_movements (product_id);

CREATE INDEX IF NOT EXISTS idx_stock_movements_type
    ON stock_movements (movement_type);

CREATE INDEX IF NOT EXISTS idx_stock_movements_reference
    ON stock_movements (reference_type, reference_id);

CREATE INDEX IF NOT EXISTS idx_stock_movements_created_by
    ON stock_movements (created_by);

CREATE INDEX IF NOT EXISTS idx_stock_movements_deleted_at
    ON stock_movements (deleted_at);

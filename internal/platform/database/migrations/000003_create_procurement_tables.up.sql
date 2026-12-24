CREATE TABLE IF NOT EXISTS suppliers (
    id UUID PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES organizations (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    code VARCHAR(50) NOT NULL,
    name VARCHAR(150) NOT NULL,
    email VARCHAR(150) NOT NULL DEFAULT '',
    phone VARCHAR(30) NOT NULL DEFAULT '',
    address TEXT NOT NULL DEFAULT '',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT uq_suppliers_org_id UNIQUE (organization_id, id)
);

CREATE INDEX IF NOT EXISTS idx_suppliers_organization_id
    ON suppliers (organization_id);

CREATE UNIQUE INDEX IF NOT EXISTS idx_suppliers_org_code
    ON suppliers (organization_id, code)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_suppliers_deleted_at
    ON suppliers (deleted_at);

CREATE TABLE IF NOT EXISTS purchase_orders (
    id UUID PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES organizations (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    branch_id UUID NOT NULL,
    supplier_id UUID NOT NULL,
    po_number VARCHAR(50) NOT NULL,
    order_date DATE NOT NULL,
    expected_date DATE,
    status VARCHAR(30) NOT NULL DEFAULT 'draft',
    subtotal BIGINT NOT NULL DEFAULT 0,
    tax_amount BIGINT NOT NULL DEFAULT 0,
    total_amount BIGINT NOT NULL DEFAULT 0,
    notes TEXT NOT NULL DEFAULT '',
    created_by UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT uq_purchase_orders_org_id UNIQUE (organization_id, id),
    CONSTRAINT fk_purchase_orders_org_branch FOREIGN KEY (organization_id, branch_id)
        REFERENCES branches (organization_id, id) ON UPDATE CASCADE ON DELETE RESTRICT,
    CONSTRAINT fk_purchase_orders_org_supplier FOREIGN KEY (organization_id, supplier_id)
        REFERENCES suppliers (organization_id, id) ON UPDATE CASCADE ON DELETE RESTRICT,
    CONSTRAINT chk_purchase_orders_status CHECK (status IN ('draft', 'pending', 'approved', 'partially_received', 'received', 'cancelled')),
    CONSTRAINT chk_purchase_orders_amounts_non_negative CHECK (subtotal >= 0 AND tax_amount >= 0 AND total_amount >= 0)
);

CREATE INDEX IF NOT EXISTS idx_purchase_orders_organization_id
    ON purchase_orders (organization_id);

CREATE INDEX IF NOT EXISTS idx_purchase_orders_branch_id
    ON purchase_orders (branch_id);

CREATE INDEX IF NOT EXISTS idx_purchase_orders_supplier_id
    ON purchase_orders (supplier_id);

CREATE INDEX IF NOT EXISTS idx_purchase_orders_status
    ON purchase_orders (status);

CREATE INDEX IF NOT EXISTS idx_purchase_orders_created_by
    ON purchase_orders (created_by);

CREATE UNIQUE INDEX IF NOT EXISTS idx_purchase_orders_org_number
    ON purchase_orders (organization_id, po_number)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_purchase_orders_deleted_at
    ON purchase_orders (deleted_at);

CREATE TABLE IF NOT EXISTS purchase_order_items (
    id UUID PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES organizations (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    purchase_order_id UUID NOT NULL,
    product_id UUID NOT NULL,
    quantity NUMERIC(18, 4) NOT NULL,
    unit_price BIGINT NOT NULL DEFAULT 0,
    subtotal BIGINT NOT NULL DEFAULT 0,
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT uq_purchase_order_items_org_id UNIQUE (organization_id, id),
    CONSTRAINT fk_purchase_order_items_org_po FOREIGN KEY (organization_id, purchase_order_id)
        REFERENCES purchase_orders (organization_id, id) ON UPDATE CASCADE ON DELETE RESTRICT,
    CONSTRAINT fk_purchase_order_items_org_product FOREIGN KEY (organization_id, product_id)
        REFERENCES products (organization_id, id) ON UPDATE CASCADE ON DELETE RESTRICT,
    CONSTRAINT chk_purchase_order_items_quantity_positive CHECK (quantity > 0),
    CONSTRAINT chk_purchase_order_items_amounts_non_negative CHECK (unit_price >= 0 AND subtotal >= 0)
);

CREATE INDEX IF NOT EXISTS idx_purchase_order_items_organization_id
    ON purchase_order_items (organization_id);

CREATE INDEX IF NOT EXISTS idx_purchase_order_items_po_id
    ON purchase_order_items (purchase_order_id);

CREATE INDEX IF NOT EXISTS idx_purchase_order_items_product_id
    ON purchase_order_items (product_id);

CREATE INDEX IF NOT EXISTS idx_purchase_order_items_deleted_at
    ON purchase_order_items (deleted_at);

CREATE TABLE IF NOT EXISTS purchase_receipts (
    id UUID PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES organizations (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    purchase_order_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    receipt_number VARCHAR(50) NOT NULL,
    receipt_date DATE NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'draft',
    received_by UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT uq_purchase_receipts_org_id UNIQUE (organization_id, id),
    CONSTRAINT fk_purchase_receipts_org_po FOREIGN KEY (organization_id, purchase_order_id)
        REFERENCES purchase_orders (organization_id, id) ON UPDATE CASCADE ON DELETE RESTRICT,
    CONSTRAINT fk_purchase_receipts_org_warehouse FOREIGN KEY (organization_id, warehouse_id)
        REFERENCES warehouses (organization_id, id) ON UPDATE CASCADE ON DELETE RESTRICT,
    CONSTRAINT chk_purchase_receipts_status CHECK (status IN ('draft', 'received', 'cancelled'))
);

CREATE INDEX IF NOT EXISTS idx_purchase_receipts_organization_id
    ON purchase_receipts (organization_id);

CREATE INDEX IF NOT EXISTS idx_purchase_receipts_po_id
    ON purchase_receipts (purchase_order_id);

CREATE INDEX IF NOT EXISTS idx_purchase_receipts_warehouse_id
    ON purchase_receipts (warehouse_id);

CREATE INDEX IF NOT EXISTS idx_purchase_receipts_status
    ON purchase_receipts (status);

CREATE INDEX IF NOT EXISTS idx_purchase_receipts_received_by
    ON purchase_receipts (received_by);

CREATE UNIQUE INDEX IF NOT EXISTS idx_purchase_receipts_org_number
    ON purchase_receipts (organization_id, receipt_number)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_purchase_receipts_deleted_at
    ON purchase_receipts (deleted_at);

CREATE TABLE IF NOT EXISTS purchase_receipt_items (
    id UUID PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES organizations (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    purchase_receipt_id UUID NOT NULL,
    purchase_order_item_id UUID NOT NULL,
    product_id UUID NOT NULL,
    quantity_received NUMERIC(18, 4) NOT NULL,
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_purchase_receipt_items_org_receipt FOREIGN KEY (organization_id, purchase_receipt_id)
        REFERENCES purchase_receipts (organization_id, id) ON UPDATE CASCADE ON DELETE RESTRICT,
    CONSTRAINT fk_purchase_receipt_items_org_po_item FOREIGN KEY (organization_id, purchase_order_item_id)
        REFERENCES purchase_order_items (organization_id, id) ON UPDATE CASCADE ON DELETE RESTRICT,
    CONSTRAINT fk_purchase_receipt_items_org_product FOREIGN KEY (organization_id, product_id)
        REFERENCES products (organization_id, id) ON UPDATE CASCADE ON DELETE RESTRICT,
    CONSTRAINT chk_purchase_receipt_items_quantity_positive CHECK (quantity_received > 0)
);

CREATE INDEX IF NOT EXISTS idx_purchase_receipt_items_organization_id
    ON purchase_receipt_items (organization_id);

CREATE INDEX IF NOT EXISTS idx_purchase_receipt_items_receipt_id
    ON purchase_receipt_items (purchase_receipt_id);

CREATE INDEX IF NOT EXISTS idx_purchase_receipt_items_po_item_id
    ON purchase_receipt_items (purchase_order_item_id);

CREATE INDEX IF NOT EXISTS idx_purchase_receipt_items_product_id
    ON purchase_receipt_items (product_id);

CREATE INDEX IF NOT EXISTS idx_purchase_receipt_items_deleted_at
    ON purchase_receipt_items (deleted_at);

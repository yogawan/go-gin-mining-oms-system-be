CREATE TABLE IF NOT EXISTS organizations (
    id UUID PRIMARY KEY,
    code VARCHAR(50) NOT NULL,
    name VARCHAR(150) NOT NULL,
    legal_name VARCHAR(200) NOT NULL DEFAULT '',
    email VARCHAR(150) NOT NULL DEFAULT '',
    phone VARCHAR(30) NOT NULL DEFAULT '',
    address TEXT NOT NULL DEFAULT '',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_organizations_code
    ON organizations (code)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_organizations_deleted_at
    ON organizations (deleted_at);

CREATE TABLE IF NOT EXISTS branches (
    id UUID PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES organizations (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    code VARCHAR(50) NOT NULL,
    name VARCHAR(150) NOT NULL,
    address TEXT NOT NULL DEFAULT '',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT uq_branches_org_id UNIQUE (organization_id, id)
);

CREATE INDEX IF NOT EXISTS idx_branches_organization_id
    ON branches (organization_id);

CREATE UNIQUE INDEX IF NOT EXISTS idx_branches_org_code
    ON branches (organization_id, code)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_branches_deleted_at
    ON branches (deleted_at);

CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES organizations (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    branch_id UUID,
    name VARCHAR(150) NOT NULL,
    email VARCHAR(150) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    phone VARCHAR(30) NOT NULL DEFAULT '',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    last_login_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_users_org_branch FOREIGN KEY (organization_id, branch_id)
        REFERENCES branches (organization_id, id) ON UPDATE CASCADE ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS idx_users_organization_id
    ON users (organization_id);

CREATE INDEX IF NOT EXISTS idx_users_branch_id
    ON users (branch_id);

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_org_email
    ON users (organization_id, email)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_users_deleted_at
    ON users (deleted_at);

CREATE TABLE IF NOT EXISTS roles (
    id UUID PRIMARY KEY,
    organization_id UUID REFERENCES organizations (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    name VARCHAR(100) NOT NULL,
    code VARCHAR(50) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    is_system BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_roles_organization_id
    ON roles (organization_id);

CREATE INDEX IF NOT EXISTS idx_roles_code
    ON roles (code);

CREATE UNIQUE INDEX IF NOT EXISTS idx_roles_org_code
    ON roles (organization_id, code)
    WHERE organization_id IS NOT NULL AND deleted_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_roles_global_code
    ON roles (code)
    WHERE organization_id IS NULL AND deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_roles_deleted_at
    ON roles (deleted_at);

CREATE TABLE IF NOT EXISTS permissions (
    id UUID PRIMARY KEY,
    code VARCHAR(100) NOT NULL,
    name VARCHAR(150) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    module VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_permissions_code
    ON permissions (code)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_permissions_module
    ON permissions (module);

CREATE INDEX IF NOT EXISTS idx_permissions_deleted_at
    ON permissions (deleted_at);

CREATE TABLE IF NOT EXISTS user_roles (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES roles (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    branch_id UUID REFERENCES branches (id) ON UPDATE CASCADE ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_user_roles_user_id
    ON user_roles (user_id);

CREATE INDEX IF NOT EXISTS idx_user_roles_role_id
    ON user_roles (role_id);

CREATE INDEX IF NOT EXISTS idx_user_roles_branch_id
    ON user_roles (branch_id);

CREATE UNIQUE INDEX IF NOT EXISTS idx_user_roles_global
    ON user_roles (user_id, role_id)
    WHERE branch_id IS NULL AND deleted_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_user_roles_branch
    ON user_roles (user_id, role_id, branch_id)
    WHERE branch_id IS NOT NULL AND deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_user_roles_deleted_at
    ON user_roles (deleted_at);

CREATE TABLE IF NOT EXISTS role_permissions (
    id UUID PRIMARY KEY,
    role_id UUID NOT NULL REFERENCES roles (id) ON UPDATE CASCADE ON DELETE CASCADE,
    permission_id UUID NOT NULL REFERENCES permissions (id) ON UPDATE CASCADE ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_role_permissions_role_id
    ON role_permissions (role_id);

CREATE INDEX IF NOT EXISTS idx_role_permissions_permission_id
    ON role_permissions (permission_id);

CREATE UNIQUE INDEX IF NOT EXISTS idx_role_permissions_role_perm
    ON role_permissions (role_id, permission_id)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_role_permissions_deleted_at
    ON role_permissions (deleted_at);

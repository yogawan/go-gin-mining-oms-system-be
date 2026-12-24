package database

import (
	"testing"
	"testing/fstest"

	"gorm.io/gorm"
)

func TestNewMigrator_Validation(t *testing.T) {
	t.Parallel()

	if _, err := NewMigrator(nil, fstest.MapFS{}, discardLogger()); err == nil {
		t.Fatal("expected error for nil db")
	}
	if _, err := NewMigrator(&gorm.DB{}, nil, discardLogger()); err == nil {
		t.Fatal("expected error for nil fs.FS")
	}
}

func TestLoadMigrations_OrderingAndPairing(t *testing.T) {
	t.Parallel()

	fsys := fstest.MapFS{
		".gitkeep":                         {Data: []byte{}},
		"000002_create_inventory.up.sql":   {Data: []byte("CREATE TABLE warehouses (id UUID);")},
		"000002_create_inventory.down.sql": {Data: []byte("DROP TABLE warehouses;")},
		"000001_create_identity.up.sql":    {Data: []byte("CREATE TABLE organizations (id UUID);")},
		"000001_create_identity.down.sql":  {Data: []byte("DROP TABLE organizations;")},
		"README.md":                        {Data: []byte("ignored")},
	}

	m, err := NewMigrator(&gorm.DB{}, fsys, discardLogger())
	if err != nil {
		t.Fatalf("NewMigrator failed: %v", err)
	}

	migs := m.Migrations()
	if len(migs) != 2 {
		t.Fatalf("expected 2 migrations, got %d", len(migs))
	}
	if migs[0].Version != 1 || migs[0].Name != "create_identity" {
		t.Fatalf("unexpected first migration: %+v", migs[0])
	}
	if migs[1].Version != 2 || migs[1].Name != "create_inventory" {
		t.Fatalf("unexpected second migration: %+v", migs[1])
	}
	if migs[0].UpSQL == "" || migs[0].DownSQL == "" {
		t.Fatal("expected both up and down SQL to be loaded")
	}
}

func TestLoadMigrations_DuplicateVersionFails(t *testing.T) {
	t.Parallel()

	fsys := fstest.MapFS{
		"000001_first.up.sql":  {Data: []byte("SELECT 1;")},
		"000001_second.up.sql": {Data: []byte("SELECT 2;")},
	}

	if _, err := NewMigrator(&gorm.DB{}, fsys, discardLogger()); err == nil {
		t.Fatal("expected error for duplicate up migration version")
	}
}

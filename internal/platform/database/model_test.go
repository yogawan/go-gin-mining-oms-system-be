package database

import (
	"reflect"
	"testing"

	"github.com/google/uuid"
)

func TestBaseModel_BeforeCreate_GeneratesUUID(t *testing.T) {
	t.Parallel()

	m := &BaseModel{}
	if err := m.BeforeCreate(nil); err != nil {
		t.Fatalf("BeforeCreate returned unexpected error: %v", err)
	}
	if m.ID == uuid.Nil {
		t.Fatal("expected BeforeCreate to generate a non-nil UUID")
	}
}

func TestBaseModel_BeforeCreate_PreservesExistingUUID(t *testing.T) {
	t.Parallel()

	existing := uuid.New()
	m := &BaseModel{ID: existing}
	if err := m.BeforeCreate(nil); err != nil {
		t.Fatalf("BeforeCreate returned unexpected error: %v", err)
	}
	if m.ID != existing {
		t.Fatalf("expected UUID %s to be preserved, got %s", existing, m.ID)
	}
}

func TestBaseModel_GORMTags(t *testing.T) {
	t.Parallel()

	typ := reflect.TypeOf(BaseModel{})
	tests := []struct {
		field string
		want  string
	}{
		{field: "ID", want: "type:uuid;primaryKey"},
		{field: "CreatedAt", want: "type:timestamptz;not null;autoCreateTime"},
		{field: "UpdatedAt", want: "type:timestamptz;not null;autoUpdateTime"},
		{field: "DeletedAt", want: "type:timestamptz;index"},
	}

	for _, tc := range tests {
		f, ok := typ.FieldByName(tc.field)
		if !ok {
			t.Fatalf("missing field %s on BaseModel", tc.field)
		}
		if got := f.Tag.Get("gorm"); got != tc.want {
			t.Errorf("field %s gorm tag = %q, want %q", tc.field, got, tc.want)
		}
	}
}

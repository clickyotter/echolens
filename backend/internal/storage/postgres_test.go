package storage

import (
	"context"
	"os"
	"testing"
)

func TestOpenPostgresWithoutConfig(t *testing.T) {
	old := os.Getenv("ECHOLENS_DATABASE_URL")
	os.Unsetenv("ECHOLENS_DATABASE_URL")
	defer os.Setenv("ECHOLENS_DATABASE_URL", old)
	db, err := OpenPostgres(context.Background())
	if err != nil || db != nil {
		t.Fatalf("expected optional database, got %v %v", db, err)
	}
}

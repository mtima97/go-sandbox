package sqlite

import (
	"os"
	"path/filepath"
	"testing"
)

func newTestDB(t *testing.T) Db {
	t.Helper()

	db, err := NewDB(filepath.Join(t.TempDir(), "cv_test.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})

	schema, err := os.ReadFile("schema.sql")
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}

	if _, err := db.db.Exec(string(schema)); err != nil {
		t.Fatalf("create schema: %v", err)
	}

	return db
}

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

	if _, err := db.conn.Exec(string(schema)); err != nil {
		t.Fatalf("create schema: %v", err)
	}

	return db
}

func seedRussianResume(t *testing.T, db Db, residence string) {
	t.Helper()

	if _, err := db.conn.Exec("insert into lang (id, code_name) values (?, ?)", languageIDRu, languageCodeRu); err != nil {
		t.Fatalf("insert language: %v", err)
	}

	result, err := db.conn.Exec("insert into resume default values")
	if err != nil {
		t.Fatalf("insert resume: %v", err)
	}

	resumeID, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("get resume ID: %v", err)
	}

	if _, err := db.conn.Exec("insert into resume_t9n (resume_id, lang_id, residence) values (?, ?, ?)", resumeID, languageIDRu, residence); err != nil {
		t.Fatalf("insert resume translation: %v", err)
	}
}

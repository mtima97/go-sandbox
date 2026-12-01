package sqlite

import (
	"context"
	"testing"
)

func TestGetResume(t *testing.T) {
	db := newTestDB(t)
	const wantResidence = "Тестовый город"
	seedRussianResume(t, db, wantResidence)

	resume, err := db.GetResume(context.Background(), languageCodeRu)
	if err != nil {
		t.Fatalf("GetResume: %v", err)
	}

	if !resume.Residence.Valid {
		t.Fatal("expected resume residence to be valid")
	}

	if resume.Residence.Value != wantResidence {
		t.Errorf("residence = %q, want %q", resume.Residence.Value, wantResidence)
	}
}

func TestGetResumeRejectsUnsupportedLanguage(t *testing.T) {
	db := newTestDB(t)

	_, err := db.GetResume(context.Background(), "de")
	if err == nil {
		t.Fatal("expected unsupported language error")
	}
}

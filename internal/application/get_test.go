package application

import (
	"context"
	"errors"
	"test/internal/domain"
	"testing"
)

func TestGetCVReturnsError(t *testing.T) {
	repo := &RepositoryMock{
		GetResumeFunc: func(_ context.Context, _ string) (domain.Resume, error) {
			return domain.Resume{}, errors.New("error text")
		},
	}

	_, err := NewCVService(repo).GetCV(t.Context(), "ru")

	if err == nil {
		t.Fatal("empty error")
	}

	if got := err.Error(); got != "get resume: error text" {
		t.Errorf("not expected error: %s", got)
	}
}

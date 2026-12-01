package application

import (
	"context"

	"test/internal/domain"
)

type Repository interface {
	GetResume(ctx context.Context, langCode string) (domain.Resume, error)
	GetProjects(ctx context.Context, langCode string) ([]domain.Project, error)
	GetExperiences(ctx context.Context, langCode string) ([]domain.Experience, error)
	GetEducation(ctx context.Context, langCode string) ([]domain.Education, error)
	GetProficiencies(ctx context.Context, langCode string) ([]domain.Proficiency, error)
	GetSkills(ctx context.Context) ([]domain.Skill, error)
}

package application

import (
	"context"

	"test/internal/domain"
)

type Repository interface {
	GetResume(ctx context.Context, langID int) (domain.Resume, error)
	GetProjects(ctx context.Context, langID int) ([]domain.Project, error)
	GetExperiences(ctx context.Context, langID int) ([]domain.Experience, error)
	GetEducation(ctx context.Context, langID int) ([]domain.Education, error)
	GetProficiencies(ctx context.Context, langID int) ([]domain.Proficiency, error)
	GetSkills(ctx context.Context) ([]domain.Skill, error)
}

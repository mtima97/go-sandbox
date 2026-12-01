package application

import (
	"context"
	"fmt"

	"test/internal/domain"
)

type CVService struct {
	repo Repository
}

func NewCVService(repo Repository) *CVService {
	return &CVService{repo: repo}
}

func (s *CVService) GetCV(ctx context.Context, langCode string) (domain.CV, error) {
	var cv domain.CV

	resume, err := s.repo.GetResume(ctx, langCode)
	if err != nil {
		return domain.CV{}, fmt.Errorf("get resume: %w", err)
	}
	cv.Resume = resume

	projects, err := s.repo.GetProjects(ctx, langCode)
	if err != nil {
		return domain.CV{}, fmt.Errorf("get projects: %w", err)
	}
	cv.Projects = projects

	experiences, err := s.repo.GetExperiences(ctx, langCode)
	if err != nil {
		return domain.CV{}, fmt.Errorf("get experiences: %w", err)
	}
	cv.Experiences = experiences

	education, err := s.repo.GetEducation(ctx, langCode)
	if err != nil {
		return domain.CV{}, fmt.Errorf("get education: %w", err)
	}
	cv.Education = education

	proficiencies, err := s.repo.GetProficiencies(ctx, langCode)
	if err != nil {
		return domain.CV{}, fmt.Errorf("get proficiencies: %w", err)
	}
	cv.Proficiencies = proficiencies

	skills, err := s.repo.GetSkills(ctx)
	if err != nil {
		return domain.CV{}, fmt.Errorf("get skills: %w", err)
	}
	cv.Skills = skills

	return cv, nil
}

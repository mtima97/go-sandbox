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

func (s *CVService) GetCV(ctx context.Context, langID int) (domain.CV, error) {
	var cv domain.CV

	resume, err := s.repo.GetResume(ctx, langID)
	if err != nil {
		return domain.CV{}, fmt.Errorf("get resume: %w", err)
	}
	cv.Resume = resume

	projects, err := s.repo.GetProjects(ctx, langID)
	if err != nil {
		return domain.CV{}, fmt.Errorf("get projects: %w", err)
	}
	cv.Projects = projects

	experiences, err := s.repo.GetExperiences(ctx, langID)
	if err != nil {
		return domain.CV{}, fmt.Errorf("get experiences: %w", err)
	}
	cv.Experiences = experiences

	education, err := s.repo.GetEducation(ctx, langID)
	if err != nil {
		return domain.CV{}, fmt.Errorf("get education: %w", err)
	}
	cv.Education = education

	proficiencies, err := s.repo.GetProficiencies(ctx, langID)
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

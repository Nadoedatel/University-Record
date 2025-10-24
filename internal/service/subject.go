package service

import (
	"backend/internal/models"
	"backend/internal/repository"
	"context"
	"errors"
)

type SubjectService struct {
	repo *repository.SubjectRepo
}

func NewSubjectService(repo *repository.SubjectRepo) *SubjectService {
	return &SubjectService{repo: repo}
}

// Получить все предметы
func (s *SubjectService) GetAllSubjects(ctx context.Context) ([]models.Subject, error) {
	return s.repo.GetAllSubjects(ctx)
}

// Создать предмет
func (s *SubjectService) CreateSubject(ctx context.Context, req *models.Subject) error {
	// Валидация
	if req.Name == "" {
		return errors.New("subject name is required")
	}

	if req.Hours <= 0 {
		return errors.New("hours must be positive")
	}

	subject := &models.Subject{
		Name:  req.Name,
		Hours: req.Hours,
	}

	return s.repo.CreateSubject(ctx, subject)
}

// Получить предмет по ID
func (s *SubjectService) GetSubjectByID(ctx context.Context, id int) (*models.Subject, error) {
	if id <= 0 {
		return nil, errors.New("invalid subject ID")
	}

	return s.repo.GetSubjectByID(ctx, id)
}

package service

import (
	"backend/internal/models"
	"backend/internal/repository"
	"context"
	"errors"
)

type TeacherService struct {
	repo *repository.TeacherRepo
}

func NewTeacherService(repo *repository.TeacherRepo) *TeacherService {
	return &TeacherService{repo: repo}
}

// Получить всех преподавателей
func (s *TeacherService) GetAllTeachers(ctx context.Context) ([]models.Teacher, error) {
	return s.repo.GetAllTeachers(ctx)
}

// Создать преподавателя
func (s *TeacherService) CreateTeacher(ctx context.Context, req *models.Teacher) error {
	// Валидация
	if req.Name == "" || req.LastName == "" {
		return errors.New("name and last name are required")
	}

	teacher := &models.Teacher{
		Name:       req.Name,
		LastName:   req.LastName,
		MiddleName: req.MiddleName,
	}

	return s.repo.CreateTeacher(ctx, teacher)
}

// Получить преподавателя по ID
func (s *TeacherService) GetTeacherByID(ctx context.Context, id int) (*models.Teacher, error) {
	if id <= 0 {
		return nil, errors.New("invalid teacher ID")
	}

	return s.repo.GetTeacherByID(ctx, id)
}

package service

import (
	"backend/internal/models"
	"backend/internal/repository"
	"context"
	"errors"
	"strconv"
)

type GradeService struct {
	repo *repository.GradeRepo
}

func NewGradeService(repo *repository.GradeRepo) *GradeService {
	return &GradeService{repo: repo}
}

// Добавить оценку
func (s *GradeService) AddGrade(ctx context.Context, grade *models.Grade) error {
	// Валидация типа оценки
	if grade.Type != "exam" && grade.Type != "test" {
		return errors.New("type must be 'exam' or 'test'")
	}

	// Валидация оценки в зависимости от типа
	if grade.Type == "exam" {
		// Экзамен: 0-10
		if grade.GradeValue < 0 || grade.GradeValue > 10 {
			return errors.New("exam grade must be between 0 and 10")
		}
	} else if grade.Type == "test" {
		// Зачет: 0-10 (дифференцированный) или 0/1 (недифференцированный)
		// Здесь можно добавить логику для is_differentiated если нужно
		if grade.GradeValue < 0 || grade.GradeValue > 10 {
			return errors.New("test grade must be between 0 and 10")
		}
	}

	// Проверяем обязательные поля
	if grade.SubjectName == "" {
		return errors.New("subject name is required")
	}

	if grade.TeacherName == "" {
		return errors.New("teacher name is required")
	}

	if grade.StudentID <= 0 {
		return errors.New("invalid student ID")
	}

	return s.repo.AddGrade(ctx, grade)
}

// Валидация оценки (можно использовать для преобразования зачет/незачет в числа)
func (s *GradeService) ValidateGrade(gradeValue string, gradeType string) (int, error) {
	if gradeType == "exam" {
		// Экзамен всегда числовой 0-10
		grade, err := strconv.Atoi(gradeValue)
		if err != nil || grade < 0 || grade > 10 {
			return 0, errors.New("exam grade must be number between 0 and 10")
		}
		return grade, nil
	}

	// Для зачетов можно добавить логику преобразования "зачет"/"незачет" в 1/0
	return 0, nil
}

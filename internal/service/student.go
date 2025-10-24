package service

import (
	"backend/internal/models"
	"backend/internal/repository"
	"context"
	"errors"
)

type StudentService struct {
	repo *repository.StudentRepo
}

func NewStudentService(repo *repository.StudentRepo) *StudentService {
	return &StudentService{repo: repo}
}

// Получить студента с его оценками
func (s *StudentService) GetStudentWithGrades(ctx context.Context, studentID int) (*models.Student, error) {
	if studentID <= 0 {
		return nil, errors.New("invalid student ID")
	}

	student, err := s.repo.GetStudentWithGrades(ctx, studentID)
	if err != nil {
		return nil, err
	}

	// Проверяем, найден ли студент
	if student.ID == 0 {
		return nil, errors.New("student not found")
	}

	return student, nil
}

// Создать студента
func (s *StudentService) CreateStudent(ctx context.Context, req *models.Student) error {
	// Валидация данных
	if req.Name == "" || req.LastName == "" {
		return errors.New("name and last name are required")
	}

	if req.Faculty == "" || req.Speciality == "" {
		return errors.New("faculty and speciality are required")
	}

	student := &models.Student{
		Name:           req.Name,
		LastName:       req.LastName,
		MiddleName:     req.MiddleName,
		Faculty:        req.Faculty,
		Speciality:     req.Speciality,
		EnrollmentDate: req.EnrollmentDate,
	}

	return s.repo.CreateStudent(ctx, student)
}

// Получить всех студентов
func (s *StudentService) GetAllStudents(ctx context.Context) ([]models.Student, error) {
	return s.repo.GetAllStudents(ctx)
}

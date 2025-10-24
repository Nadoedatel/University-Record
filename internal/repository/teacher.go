package repository

import (
	"backend/internal/models"
	"context"
	"database/sql"
)

type TeacherRepo struct {
	db *sql.DB
}

func NewTeacherRepo(db *sql.DB) *TeacherRepo {
	return &TeacherRepo{db: db}
}

// Получить всех преподавателей
func (r *TeacherRepo) GetAllTeachers(ctx context.Context) ([]models.Teacher, error) {
	query := `SELECT id, name, last_name, middle_name FROM teachers`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var teachers []models.Teacher
	for rows.Next() {
		var teacher models.Teacher
		err := rows.Scan(&teacher.ID, &teacher.Name, &teacher.LastName, &teacher.MiddleName)
		if err != nil {
			return nil, err
		}
		teachers = append(teachers, teacher)
	}

	return teachers, nil
}

// Создать преподавателя
func (r *TeacherRepo) CreateTeacher(ctx context.Context, teacher *models.Teacher) error {
	query := `INSERT INTO teachers (name, last_name, middle_name) VALUES ($1, $2, $3) RETURNING id`

	err := r.db.QueryRowContext(
		ctx, query,
		teacher.Name, teacher.LastName, teacher.MiddleName,
	).Scan(&teacher.ID)

	return err
}

// Получить преподавателя по ID
func (r *TeacherRepo) GetTeacherByID(ctx context.Context, id int) (*models.Teacher, error) {
	var teacher models.Teacher
	query := `SELECT id, name, last_name, middle_name FROM teachers WHERE id = $1`

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&teacher.ID, &teacher.Name, &teacher.LastName, &teacher.MiddleName,
	)
	if err != nil {
		return nil, err
	}

	return &teacher, nil
}

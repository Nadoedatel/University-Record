package repository

import (
	"backend/internal/models"
	"context"
	"database/sql"
)

type SubjectRepo struct {
	db *sql.DB
}

func NewSubjectRepo(db *sql.DB) *SubjectRepo {
	return &SubjectRepo{db: db}
}

// Получить все предметы
func (r *SubjectRepo) GetAllSubjects(ctx context.Context) ([]models.Subject, error) {
	query := `SELECT id, name, hours FROM subjects`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subjects []models.Subject
	for rows.Next() {
		var subject models.Subject
		err := rows.Scan(&subject.ID, &subject.Name, &subject.Hours)
		if err != nil {
			return nil, err
		}
		subjects = append(subjects, subject)
	}

	return subjects, nil
}

// Создать предмет
func (r *SubjectRepo) CreateSubject(ctx context.Context, subject *models.Subject) error {
	query := `INSERT INTO subjects (name, hours) VALUES ($1, $2) RETURNING id`

	err := r.db.QueryRowContext(ctx, query, subject.Name, subject.Hours).Scan(&subject.ID)
	return err
}

// Получить предмет по ID
func (r *SubjectRepo) GetSubjectByID(ctx context.Context, id int) (*models.Subject, error) {
	var subject models.Subject
	query := `SELECT id, name, hours FROM subjects WHERE id = $1`

	err := r.db.QueryRowContext(ctx, query, id).Scan(&subject.ID, &subject.Name, &subject.Hours)
	if err != nil {
		return nil, err
	}

	return &subject, nil
}

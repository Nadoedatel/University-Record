package repository

import (
	"backend/internal/models"
	"context"
	"database/sql"
	"fmt"
)

type GradeRepo struct {
	db *sql.DB
}

func NewGradeRepo(db *sql.DB) *GradeRepo {
	return &GradeRepo{db: db}
}

func (r *GradeRepo) AddGrade(ctx context.Context, grade *models.Grade) error {
	query := `
        INSERT INTO grades (student_id, subject_id, teacher_id, grade_value, type, grade_date) 
        VALUES ($1, $2, $3, $4, $5, $6)
    `

	// Нужно получить ID предмета и преподавателя по имени
	subjectID, err := r.getSubjectIDByName(ctx, grade.SubjectName)
	if err != nil {
		return err
	}

	teacherID, err := r.getTeacherIDByName(ctx, grade.TeacherName)
	if err != nil {
		return err
	}

	_, err = r.db.ExecContext(
		ctx, query,
		grade.StudentID, subjectID, teacherID,
		grade.GradeValue, grade.Type, grade.GradeDate,
	)

	return err
}

func (r *GradeRepo) getSubjectIDByName(ctx context.Context, name string) (int, error) {
	var id int
	err := r.db.QueryRowContext(ctx, "SELECT id FROM subjects WHERE name = $1", name).Scan(&id)
	if err == sql.ErrNoRows {
		return 0, fmt.Errorf("subject '%s' not found", name)
	}
	return id, err
}

func (r *GradeRepo) getTeacherIDByName(ctx context.Context, lastName string) (int, error) {
	var id int
	err := r.db.QueryRowContext(ctx, "SELECT id FROM teachers WHERE last_name = $1", lastName).Scan(&id)
	if err == sql.ErrNoRows {
		return 0, fmt.Errorf("teacher with last name '%s' not found", lastName)
	}
	return id, err
}

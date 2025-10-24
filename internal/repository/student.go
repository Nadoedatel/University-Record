package repository

import (
	"backend/internal/models"
	"context"
	"database/sql"
)

type StudentRepo struct {
	db *sql.DB
}

func NewStudentRepo(db *sql.DB) *StudentRepo {
	return &StudentRepo{db: db}
}

// Получить студента с его оценками
func (r *StudentRepo) GetStudentWithGrades(ctx context.Context, studentID int) (*models.Student, error) {
	query := `
        SELECT 
            s.id, s.name, s.last_name, s.middle_name, s.faculty, s.speciality, s.enrollment_date,
            subj.name as subject_name, subj.hours as subject_hours,
            g.grade_value, g.type, g.grade_date,
            t.last_name as teacher_name
        FROM students s
        LEFT JOIN grades g ON s.id = g.student_id
        LEFT JOIN subjects subj ON g.subject_id = subj.id  
        LEFT JOIN teachers t ON g.teacher_id = t.id
        WHERE s.id = $1
        ORDER BY g.grade_date DESC
    `

	rows, err := r.db.QueryContext(ctx, query, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var student models.Student
	student.Grades = make([]models.Grade, 0)

	for rows.Next() {
		var grade models.Grade
		err := rows.Scan(
			&student.ID, &student.Name, &student.LastName, &student.MiddleName,
			&student.Faculty, &student.Speciality, &student.EnrollmentDate,
			&grade.SubjectName, &grade.SubjectHours,
			&grade.GradeValue, &grade.Type, &grade.GradeDate,
			&grade.TeacherName,
		)
		if err != nil {
			return nil, err
		}

		if grade.SubjectName != "" {
			student.Grades = append(student.Grades, grade)
		}
	}

	return &student, nil
}

// Создать студента
func (r *StudentRepo) CreateStudent(ctx context.Context, student *models.Student) error {
	query := `
        INSERT INTO students (name, last_name, middle_name, faculty, speciality, enrollment_date) 
        VALUES ($1, $2, $3, $4, $5, $6) 
        RETURNING id
    `

	err := r.db.QueryRowContext(
		ctx, query,
		student.Name, student.LastName, student.MiddleName,
		student.Faculty, student.Speciality, student.EnrollmentDate,
	).Scan(&student.ID)

	return err
}

// Получить всех студентов
func (r *StudentRepo) GetAllStudents(ctx context.Context) ([]models.Student, error) {
	query := `SELECT id, name, last_name, middle_name, faculty, speciality, enrollment_date FROM students`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []models.Student
	for rows.Next() {
		var student models.Student
		err := rows.Scan(
			&student.ID, &student.Name, &student.LastName, &student.MiddleName,
			&student.Faculty, &student.Speciality, &student.EnrollmentDate,
		)
		if err != nil {
			return nil, err
		}
		students = append(students, student)
	}

	return students, nil
}

package repository

import (
	"backend/internal/models"
	"context"
	"database/sql"
	"fmt"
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
            s.id, s.name, s.last_name, s.middle_name, s.faculty, s.speciality, s.enrollment_date, s.group_name,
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

	rows, err := r.db.QueryContext(ctx, query, studentID) // ← Параметр studentID добавлен здесь
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var student models.Student
	var studentInitialized bool

	for rows.Next() {
		var (
			subjectName  sql.NullString
			subjectHours sql.NullInt32
			gradeValue   sql.NullInt32
			gradeType    sql.NullString
			gradeDate    sql.NullString
			teacherName  sql.NullString
		)

		err := rows.Scan(
			&student.ID, &student.Name, &student.LastName, &student.MiddleName,
			&student.Faculty, &student.Speciality, &student.EnrollmentDate, &student.GroupName,
			&subjectName, &subjectHours,
			&gradeValue, &gradeType, &gradeDate,
			&teacherName,
		)
		if err != nil {
			return nil, err
		}

		// Инициализируем студента только один раз
		if !studentInitialized {
			student.Grades = make([]models.Grade, 0)
			studentInitialized = true
		}

		// Добавляем оценку только если есть данные о предмете
		if subjectName.Valid {
			grade := models.Grade{
				SubjectName:  subjectName.String,
				SubjectHours: int(subjectHours.Int32),
				GradeValue:   int(gradeValue.Int32),
				Type:         gradeType.String,
				GradeDate:    gradeDate.String,
				TeacherName:  teacherName.String,
			}
			student.Grades = append(student.Grades, grade)
		}
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	// Если студент не найден
	if !studentInitialized {
		return nil, fmt.Errorf("student not found with ID: %d", studentID)
	}

	return &student, nil
}

// Создать студента
func (r *StudentRepo) CreateStudent(ctx context.Context, student *models.Student) error {
	query := `
        INSERT INTO students (name, last_name, middle_name, faculty, speciality, enrollment_date, group_name) 
        VALUES ($1, $2, $3, $4, $5, $6, $7) 
        RETURNING id
    `

	err := r.db.QueryRowContext(
		ctx, query,
		student.Name, student.LastName, student.MiddleName,
		student.Faculty, student.Speciality, student.EnrollmentDate, student.GroupName,
	).Scan(&student.ID)

	return err
}

// Получить всех студентов с оценками
func (r *StudentRepo) GetAllStudents(ctx context.Context) ([]models.Student, error) {
	query := `
        SELECT 
            s.id, s.name, s.last_name, s.middle_name, s.faculty, s.speciality, s.enrollment_date, s.group_name,
            subj.name as subject_name, subj.hours as subject_hours,
            g.grade_value, g.type, g.grade_date,
            t.last_name as teacher_name
        FROM students s
        LEFT JOIN grades g ON s.id = g.student_id
        LEFT JOIN subjects subj ON g.subject_id = subj.id  
        LEFT JOIN teachers t ON g.teacher_id = t.id
        ORDER BY s.id, g.grade_date DESC
    `

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []models.Student
	var currentStudent *models.Student

	for rows.Next() {
		var studentID int
		var student models.Student
		var (
			subjectName  sql.NullString
			subjectHours sql.NullInt32
			gradeValue   sql.NullInt32
			gradeType    sql.NullString
			gradeDate    sql.NullString
			teacherName  sql.NullString
		)

		err := rows.Scan(
			&studentID, &student.Name, &student.LastName, &student.MiddleName,
			&student.Faculty, &student.Speciality, &student.EnrollmentDate, &student.GroupName,
			&subjectName, &subjectHours,
			&gradeValue, &gradeType, &gradeDate,
			&teacherName,
		)
		if err != nil {
			return nil, err
		}

		if currentStudent == nil || currentStudent.ID != studentID {
			student.ID = studentID
			student.Grades = make([]models.Grade, 0)
			students = append(students, student)
			currentStudent = &students[len(students)-1]
		}

		if subjectName.Valid {
			grade := models.Grade{
				SubjectName:  subjectName.String,
				SubjectHours: int(subjectHours.Int32),
				GradeValue:   int(gradeValue.Int32),
				Type:         gradeType.String,
				GradeDate:    gradeDate.String,
				TeacherName:  teacherName.String,
			}
			currentStudent.Grades = append(currentStudent.Grades, grade)
		}
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return students, nil
}

// GetAllGroups - получить все группы
func (r *StudentRepo) GetAllGroups(ctx context.Context) ([]string, error) {
	var groups []string
	query := `SELECT DISTINCT group_name FROM students ORDER BY group_name`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var group string
		if err := rows.Scan(&group); err != nil {
			return nil, err
		}
		groups = append(groups, group)
	}

	return groups, nil
}

// GetStudentsByGroup - получить студентов по группе
func (r *StudentRepo) GetStudentsByGroup(ctx context.Context, group string) ([]models.Student, error) {
	var students []models.Student
	query := `SELECT id, name, last_name, middle_name, faculty, speciality, enrollment_date, group_name 
              FROM students WHERE group_name = $1`

	rows, err := r.db.QueryContext(ctx, query, group)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var student models.Student
		err := rows.Scan(
			&student.ID, &student.Name, &student.LastName, &student.MiddleName,
			&student.Faculty, &student.Speciality, &student.EnrollmentDate, &student.GroupName,
		)
		if err != nil {
			return nil, err
		}
		students = append(students, student)
	}

	return students, nil
}

// Получить студентов по ФИО с их оценками
/*
func (r *StudentRepo) GetStudentsByFIO(ctx context.Context, name string, lastName string, middleName string) ([]models.Student, error) {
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
        WHERE s.name ILIKE $1 AND s.last_name ILIKE $2 AND s.middle_name ILIKE $3
        ORDER BY s.id, g.grade_date DESC
    `

	rows, err := r.db.QueryContext(ctx, query,
		"%"+name+"%",
		"%"+lastName+"%",
		"%"+middleName+"%",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []models.Student
	var currentStudent *models.Student

	for rows.Next() {
		var studentID int
		var student models.Student
		var (
			subjectName  sql.NullString
			subjectHours sql.NullInt32
			gradeValue   sql.NullInt32
			gradeType    sql.NullString
			gradeDate    sql.NullString
			teacherName  sql.NullString
		)

		err := rows.Scan(
			&studentID, &student.Name, &student.LastName, &student.MiddleName,
			&student.Faculty, &student.Speciality, &student.EnrollmentDate,
			&subjectName, &subjectHours,
			&gradeValue, &gradeType, &gradeDate,
			&teacherName,
		)
		if err != nil {
			return nil, err
		}

		if currentStudent == nil || currentStudent.ID != studentID {
			student.ID = studentID
			student.Grades = make([]models.Grade, 0)
			students = append(students, student)
			currentStudent = &students[len(students)-1]
		}

		if subjectName.Valid {
			grade := models.Grade{
				SubjectName:  subjectName.String,
				SubjectHours: int(subjectHours.Int32),
				GradeValue:   int(gradeValue.Int32),
				Type:         gradeType.String,
				GradeDate:    gradeDate.String,
				TeacherName:  teacherName.String,
			}
			currentStudent.Grades = append(currentStudent.Grades, grade)
		}
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	if len(students) == 0 {
		return nil, fmt.Errorf("student not found: %s %s %s", lastName, name, middleName)
	}

	return students, nil
}
*/

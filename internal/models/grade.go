package models

type Grade struct {
	StudentID    uint   `json:"student_id" db:"student_id"`
	SubjectName  string `json:"subject_name" db:"subject_name"`
	SubjectHours int    `json:"subject_hours" db:"subject_hours"`
	GradeValue   int    `json:"grade_value" db:"grade_value"`
	Type         string `json:"type" db:"type"`
	GradeDate    string `json:"grade_date" db:"grade_date"`
	TeacherName  string `json:"teacher_name" db:"teacher_name"`
}

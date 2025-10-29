package models

type Student struct {
	ID             int     `json:"id" db:"id"`
	Name           string  `json:"name" db:"name"`
	LastName       string  `json:"last_name" db:"last_name"`
	MiddleName     string  `json:"middle_name" db:"middle_name"`
	Faculty        string  `json:"faculty" db:"faculty"`
	Speciality     string  `json:"speciality" db:"speciality"`
	EnrollmentDate string  `json:"enrollment_date" db:"enrollment_date"`
	GroupName      string  `json:"group_name" db:"group_name"`
	Grades         []Grade `json:"grades" db:"grades"`
}

package models

type Teacher struct {
	ID         int    `json:"id" db:"id"`
	Name       string `json:"name" db:"name"`
	LastName   string `json:"last_name" db:"last_name"`
	MiddleName string `json:"middle_name" db:"middle_name"`
}

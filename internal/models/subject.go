package models

type Subject struct {
	ID    int    `json:"id" db:"id"`
	Name  string `json:"name" db:"name"`
	Hours int    `json:"hours" db:"hours"`
}

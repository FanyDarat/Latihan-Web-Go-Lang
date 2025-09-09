package models

import (
	"database/sql"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

var db *sql.DB

func SetDb(database *sql.DB) {
	db = database
}

func GetDb() *sql.DB {
	return db
}

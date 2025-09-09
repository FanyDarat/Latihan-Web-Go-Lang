package handler

import (
	"Web/models"
	"encoding/json"
	"log"
	"net/http"
)

func CreateUserTable() {
	db := models.GetDb()
	if db == nil {
		log.Fatal("Database connection is not initialized")
	}

	query := `CREATE TABLE IF NOT EXISTS users (
		id INT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(100) NOT NULL,
		email VARCHAR(100) NOT NULL UNIQUE
	);`

	_, err := db.Exec(query)
	if err != nil {
		log.Fatal("Failed to create users table:", err)
	}
	log.Println("Users table created")
}

func CreateUsers(w http.ResponseWriter, r *http.Request) {
	db := models.GetDb()

	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, err.Error()+" Invalid request payload", http.StatusBadRequest)
	}

	result, err := db.Exec("INSERT INTO users(name, email) VALUES(?, ?)", user.Name, user.Email)
	if err != nil {
		http.Error(w, err.Error()+" Failed to create user", http.StatusInternalServerError)
		return
	}
	id, _ := result.LastInsertId()
	user.ID = int(id)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func GetUsers(w http.ResponseWriter, r *http.Request) {
	db := models.GetDb()

	rows, err := db.Query("SELECT * FROM users")
	if err != nil {
		http.Error(w, err.Error()+" Failed to retrieve users", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Name, &user.Email); err != nil {
			http.Error(w, err.Error()+" Failed to scan user", http.StatusInternalServerError)
			return
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, err.Error()+" Error iterating over users", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

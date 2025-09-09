package main

import (
	"database/sql"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

func InitDB() {
	var err error
	server, err := sql.Open("mysql", "root:rafael123@tcp(127.0.0.1:3308)/")
	if err != nil {
		log.Fatal(err)
	}
	_, err = server.Exec("CREATE DATABASE IF NOT EXISTS godb")
	if err != nil {
		log.Fatal("Failed to create database:", err)
	}
	log.Println("Database created")

	db, err = sql.Open("mysql", "root:rafael123@tcp(127.0.0.1:3308)/godb")
	if err != nil {
		log.Fatal(err)
	}
	if err = db.Ping(); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	log.Println("Database connected")
}

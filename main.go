package main

import (
	"Web/handler"
	"Web/models"
	"fmt"
	"net/http"
)

func main() {
	InitDB()
	models.SetDb(db)
	handler.CreateUserTable()

	http.HandleFunc("/", helloHandleFunc)
	http.HandleFunc("/users", func(writer http.ResponseWriter, request *http.Request) {
		if request.Method == "GET" {
			handler.GetUsers(writer, request)
		} else if request.Method == "POST" {
			handler.CreateUsers(writer, request)
		} else {
			http.Error(writer, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	http.ListenAndServe(":8080", nil)
}

func helloHandleFunc(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hello, welcom to basic WEB!\n")
}

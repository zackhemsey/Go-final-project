package main

import (
	"net/http"
	"os"

	"Go-final-project/pkg/api"
	"Go-final-project/pkg/db"
	"Go-final-project/pkg/auth"
)

func main() {
	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}

	err := db.Init(dbFile)
	if err != nil {
		panic(err)
	}
	defer db.DB.Close()

	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}
	webDir := "./web"

	http.Handle("/", http.FileServer(http.Dir(webDir)))
	http.HandleFunc("/api/nextdate", api.NextDateHandler)
	http.HandleFunc("/api/signin", api.SigninHandler)

	http.HandleFunc("/api/task", auth.AuthMiddleware(api.TaskHandler))
	http.HandleFunc("/api/tasks", auth.AuthMiddleware(api.TasksHandler))
	http.HandleFunc("/api/task/done", auth.AuthMiddleware(api.DoneTaskHandler))

	http.ListenAndServe(":"+port, nil)
}

package api

import (
	"Go-final-project/pkg/db"
	"encoding/json"

	"net/http"
)

type tasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func TasksHandler(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if err := recover(); err != nil {
			http.Error(w, `{"error":"Internal server error"}`, http.StatusInternalServerError)
		}
	}()
	tasks, err := db.Tasks(50)
	if err != nil {
		http.Error(w, `{"error":"Database error"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"tasks": tasks})
}

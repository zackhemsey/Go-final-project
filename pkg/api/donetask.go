package api 

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"
	"Go-final-project/pkg/db"

)

func DoneTaskHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, `{"error":"id required"}`, http.StatusBadRequest)
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
		return
	}
	task, err := db.GetTask(id)
	if err != nil {
		http.Error(w, `{"error":"task not found"}`, http.StatusNotFound)
		return
	}
	if task.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			http.Error(w, `{"error":"failed to delete task"}`, http.StatusInternalServerError)
			return
		}

	} else {
		now := time.Now()
		nextDate, err := NextDate(now, task.Date, task.Repeat)
		if err != nil || nextDate == "" {
			http.Error(w, `{"error":"invalid repeat rule"}`, http.StatusBadRequest)
			return
		}
		if err := db.UpdateTaskDate(id, nextDate); err != nil {
			http.Error(w, `{"error":"failed to update task date"}`, http.StatusInternalServerError)
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{})
}
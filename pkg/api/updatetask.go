package api

import (
	"Go-final-project/pkg/db"
	"encoding/json"
	"net/http"
	"time"
)

func UpdateTaskHandler(w http.ResponseWriter, r *http.Request) {

	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		http.Error(w, `{"error":"Invalid json"}`, http.StatusBadRequest)
		return
	}
	if task.ID == 0 {
		http.Error(w, `{"error":"id required"}`, http.StatusBadRequest)
		return
	}
	if task.Title == "" {
		http.Error(w, `{"error":"Title is required"}`, http.StatusBadRequest)
		return
	}
	now := time.Now()
	nowDateOnly := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	nowDateStr := now.Format(DateFormat)
	if task.Date == "" {
		task.Date = nowDateStr
	}
	parsed, err := time.Parse(DateFormat, task.Date)
	if err != nil {
		http.Error(w, `{"error":"Invalid date format"}`, http.StatusBadRequest)
		return
	}
	parsedDateOnly := time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 0, 0, 0, 0, time.UTC)
	if task.Repeat != "" {
		next, err := NextDate(now, task.Date, task.Repeat)
		if err != nil || next == "" {
			http.Error(w, `{"error":"Invalid repeat rule"}`, http.StatusBadRequest)
			return
		}
		if parsedDateOnly.Before(nowDateOnly) {
			task.Date = next
		}
	} else {
		if parsedDateOnly.Before(nowDateOnly) {
			task.Date = nowDateStr
		}
	}

	if err := db.UpdateTask(&task); err != nil {
		http.Error(w, `{"error":"Task not found"}`, http.StatusNotFound)
		return

	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{})
}

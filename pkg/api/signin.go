package api

import (
	"encoding/json"
	"net/http"
	"os"
	"crypto/sha256"
	"encoding/hex"
	"Go-final-project/pkg/auth"
)

func SigninHandler(w http.ResponseWriter, r *http.Request) {
	var creds struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		http.Error(w, `{"error":"Invalid request"}`, http.StatusBadRequest)
		return 
	}
	envPass := os.Getenv("TODO_PASSWORD")
	if envPass == "" {
		http.Error(w, `{"error":"No password set"}`, http.StatusInternalServerError)
		return 
	}
	if creds.Password != envPass {
		http.Error(w, `{"error":"Invalid password"}`, http.StatusUnauthorized)
		return
	}

	hash := sha256.Sum256([]byte(envPass))
	hashStr := hex.EncodeToString(hash[:])
	token, err := auth.GenerateToken(hashStr)
	if err != nil {
		http.Error(w, `{"error":"Failed to create token"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"token": token})
}
package auth 

import (
	"net/http"
	"os"
	"crypto/sha256"
	"encoding/hex"
	"github.com/golang-jwt/jwt/v5"
)
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pass := os.Getenv("TODO_PASSWORD")
		if pass != "" {
			cookie, err := r.Cookie("token")
			if err != nil {
				http.Error(w, "Authentication required", http.StatusUnauthorized)
				return 
			}
			tokenStr := cookie.Value
			token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error){
				return []byte("your-secret-key"), nil 
			})
			if err != nil || !token.Valid {
				http.Error(w, "Authentication required", http.StatusUnauthorized)
				return
			}
			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				http.Error(w, "Authentication required", http.StatusUnauthorized)
				return
			}
			storedHash, ok := claims["hash"].(string)
			if !ok {
				http.Error(w, "Authentication required", http.StatusUnauthorized)
				return
			}
			currentHash := sha256.Sum256([]byte(pass))
			currentHashStr := hex.EncodeToString(currentHash[:])
			if storedHash != currentHashStr {
				http.Error(w, "Authentication required", http.StatusUnauthorized)
				return 
			}
		}
		next(w, r)
	}
}
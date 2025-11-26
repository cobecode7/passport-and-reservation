package handlers

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/dgrijalva/jwt-go"
	"golang.org/x/crypto/bcrypt"
	"passport-web-app/config"
	"passport-web-app/models"
)

// JWT claims structure
type Claims struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.StandardClaims
}

// GenerateJWT generates a new JWT token
func GenerateJWT(username, role string, cfg *config.Config) (string, error) {
	expirationTime := time.Now().Add(24 * time.Hour)
	claims := &Claims{
		Username: username,
		Role:     role,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: expirationTime.Unix(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.JWTSecret))
}

// ValidateToken validates JWT token
func ValidateToken(tokenString string, cfg *config.Config) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(cfg.JWTSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return claims, nil
}

// AuthMiddleware is a middleware to check if the user is authenticated
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cfg, err := config.LoadConfig()
		if err != nil {
			http.Error(w, "Configuration error", http.StatusInternalServerError)
			return
		}

		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Redirect(w, r, "/login", http.StatusFound)
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			// If the header doesn't have the "Bearer " prefix, try cookie
			tokenString = r.Header.Get("X-Auth-Token")
			if tokenString == "" {
				cookie, err := r.Cookie("token")
				if err != nil {
					http.Redirect(w, r, "/login", http.StatusFound)
					return
				}
				tokenString = cookie.Value
			}
		}

		claims, err := ValidateToken(tokenString, cfg)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusFound)
			return
		}

		// Add user info to request context
		ctx := context.WithValue(r.Context(), "username", claims.Username)
		ctx = context.WithValue(ctx, "role", claims.Role)
		next(w, r.WithContext(ctx))
	}
}

// Login handles POST /login
func Login(w http.ResponseWriter, r *http.Request) {
	cfg, err := config.LoadConfig()
	if err != nil {
		http.Error(w, "Configuration error", http.StatusInternalServerError)
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")

	// For demo purposes, we'll check against a hardcoded admin user
	// In a real application, this would check against the database
	var user models.User
	if username == "admin" && password == "password" {
		user.Username = "admin"
		user.Role = "admin"
	} else {
		// In a real application, this would query the database:
		// result := models.DB.Where("username = ?", username).First(&user)
		// if result.Error != nil {
		//     http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		//     return
		// }
		// err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
		// if err != nil {
		//     http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		//     return
		// }
		
		// For now, we'll just return unauthorized
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	token, err := GenerateJWT(user.Username, user.Role, cfg)
	if err != nil {
		http.Error(w, "Could not generate token", http.StatusInternalServerError)
		return
	}

	// Set token in cookie
	http.SetCookie(w, &http.Cookie{
		Name:    "token",
		Value:   token,
		Path:    "/",
		Expires: time.Now().Add(24 * time.Hour),
		HttpOnly: true,
		Secure:  cfg.Environment == "production",
	})

	// Redirect to dashboard or home page
	http.Redirect(w, r, "/", http.StatusFound)
}

// Logout handles POST /logout
func Logout(w http.ResponseWriter, r *http.Request) {
	// Clear the token cookie
	http.SetCookie(w, &http.Cookie{
		Name:    "token",
		Value:   "",
		Path:    "/",
		Expires: time.Unix(0, 0),
		HttpOnly: true,
	})

	http.Redirect(w, r, "/login", http.StatusFound)
}

// HashPassword hashes a password using bcrypt
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

// CheckPasswordHash checks if a password matches the hash
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
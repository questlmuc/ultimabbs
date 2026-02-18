package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

// ── Models ──────────────────────────────────────────────────────────────────

type Board struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Type        string `json:"type"`
}

type Message struct {
	ID        string `json:"id"`
	BoardID   string `json:"board_id"`
	Author    string `json:"author"`
	Subject   string `json:"subject"`
	Body      string `json:"body"`
	CreatedAt string `json:"created_at"`
}

type FileArea struct {
	ID          string `json:"id"`
	BoardID     string `json:"board_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	FileCount   int    `json:"file_count"`
	CreatedAt   string `json:"created_at"`
}

type AuthRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// ── Context keys ────────────────────────────────────────────────────────────

type contextKey string

const (
	ctxUserID   contextKey = "user_id"
	ctxUsername contextKey = "username"
	ctxUserRole contextKey = "role"
)

// ── Globals ─────────────────────────────────────────────────────────────────

var (
	db        *sql.DB
	jwtSecret []byte
)

// ── DB helpers ──────────────────────────────────────────────────────────────

func openDB() (*sql.DB, error) {
	host := os.Getenv("DB_HOST")
	if host == "" {
		host = "localhost"
	}
	user := os.Getenv("DB_USER")
	if user == "" {
		user = "ultuser"
	}
	pass := os.Getenv("DB_PASSWORD")
	if pass == "" {
		pass = "ultpass"
	}
	name := os.Getenv("DB_NAME")
	if name == "" {
		name = "ultimabbs"
	}
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s sslmode=disable", host, user, pass, name)
	return sql.Open("postgres", dsn)
}

func seedDB() {
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM boards").Scan(&count); err != nil {
		log.Printf("seed: boards-count err: %v", err)
		return
	}
	if count > 0 {
		return
	}
	boards := []Board{
		{ID: uuid.New().String(), Name: "General", Description: "Allgemeines Board", Type: "local"},
		{ID: uuid.New().String(), Name: "Netmail", Description: "Private Nachrichten", Type: "netmail"},
		{ID: uuid.New().String(), Name: "EchoMail", Description: "Netzwerk-Diskussionen", Type: "echomail"},
		{ID: uuid.New().String(), Name: "Elite Circle", Description: "Nur fuer Elite-User", Type: "local"},
	}
	for _, b := range boards {
		_, err := db.Exec("INSERT INTO boards (id, name, description, board_type) VALUES ($1, $2, $3, $4)",
			b.ID, b.Name, b.Description, b.Type)
		if err != nil {
			log.Printf("seed board %s: %v", b.Name, err)
		}
	}
	log.Println("seedDB: boards seeded")
}

// ── CORS middleware ─────────────────────────────────────────────────────────

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Max-Age", "86400")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ── JWT helpers ─────────────────────────────────────────────────────────────

func generateToken(userID, username, role string) (string, error) {
	claims := jwt.MapClaims{
		"sub":      userID,
		"username": username,
		"role":     role,
		"exp":      time.Now().Add(24 * time.Hour).Unix(),
		"iat":      time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

func parseToken(tokenStr string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return jwtSecret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	return claims, nil
}

// ── Auth middleware ─────────────────────────────────────────────────────────

func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			http.Error(w, `{"error":"missing or invalid authorization header"}`, http.StatusUnauthorized)
			return
		}
		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := parseToken(tokenStr)
		if err != nil {
			log.Printf("token parse error: %v", err)
			http.Error(w, `{"error":"invalid or expired token"}`, http.StatusUnauthorized)
			return
		}

		userID, ok := claims["sub"].(string)
		if !ok {
			http.Error(w, `{"error":"invalid token payload: missing sub"}`, http.StatusUnauthorized)
			return
		}
		username, _ := claims[string(ctxUsername)].(string) // Get username, default empty if missing
		role, _ := claims[string(ctxUserRole)].(string)     // Get role, default empty if missing

		ctx := context.WithValue(r.Context(), ctxUserID, userID)
		ctx = context.WithValue(ctx, ctxUsername, username)
		ctx = context.WithValue(ctx, ctxUserRole, role)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

// ── Auth handlers ───────────────────────────────────────────────────────────

func registerHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var req AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("register decode error: %v", err)
		http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
		return
	}
	if req.Username == "" || req.Password == "" {
		http.Error(w, `{"error":"username and password required"}`, http.StatusBadRequest)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 10)
	if err != nil {
		log.Printf("register hash error: %v", err)
		http.Error(w, `{"error":"internal error during password hashing"}`, http.StatusInternalServerError)
		return
	}

	userID := uuid.New().String()
	_, err = db.Exec(
		"INSERT INTO users (id, username, password_hash, role, joined_at) VALUES ($1, $2, $3, $4, $5)",
		userID, req.Username, string(hash), "user", time.Now().UTC(),
	)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique constraint") {
			http.Error(w, `{"error":"username already taken"}`, http.StatusConflict)
			return
		}
		log.Printf("register db error: %v", err)
		http.Error(w, `{"error":"internal error during user registration"}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "registered",
		"user_id": userID,
	})
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var req AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("login decode error: %v", err)
		http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
		return
	}
	if req.Username == "" || req.Password == "" {
		http.Error(w, `{"error":"username and password required"}`, http.StatusBadRequest)
		return
	}

	var userID, passwordHash, role string
	err := db.QueryRow(
		"SELECT id, password_hash, role FROM users WHERE username = $1", req.Username,
	).Scan(&userID, &passwordHash, &role)
	if err != nil {
		log.Printf("login query error for user '%s': %v", req.Username, err)
		http.Error(w, `{"error":"invalid credentials"}`, http.StatusUnauthorized)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)); err != nil {
		log.Printf("login password compare error for user '%s': %v", req.Username, err)
		http.Error(w, `{"error":"invalid credentials"}`, http.StatusUnauthorized)
		return
	}

	token, err := generateToken(userID, req.Username, role)
	if err != nil {
		log.Printf("login token generation error for user '%s': %v", req.Username, err)
		http.Error(w, `{"error":"token generation failed"}`, http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"token":    token,
		"username": req.Username,
		"role":     role,
	})
}

func meHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	userID, ok := r.Context().Value(ctxUserID).(string)
	if !ok || userID == "" {
		log.Println("meHandler: user_id not found in context")
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	username, _ := r.Context().Value(ctxUsername).(string)
	role, _ := r.Context().Value(ctxUserRole).(string)

	resp := map[string]interface{}{
		"user_id":  userID,
		"username": username,
		"role":     role,
	}
	json.NewEncoder(w).Encode(resp)
}

// ── API handlers ────────────────────────────────────────────────────────────

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	dbStatus := "not initialized"
	if db != nil {
		if err := db.Ping(); err == nil {
			dbStatus = "connected"
		} else {
			dbStatus = "disconnected"
			log.Printf("DB Ping failed: %v", err)
		}
	}
	resp := map[string]string{
		"status":  "ok",
		"service": "ultimabbs",
		"db":      dbStatus,
	}
	json.NewEncoder(w).Encode(resp)
}

func boardsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	rows, err := db.Query("SELECT id, name, description, board_type FROM boards ORDER BY name")
	if err != nil {
		log.Printf("boardsHandler query error: %v", err)
		http.Error(w, `{"error":"failed to retrieve boards"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	var boards []Board
	for rows.Next() {
		var b Board
		if err := rows.Scan(&b.ID, &b.Name, &b.Description, &b.Type); err != nil {
			log.Printf("boardsHandler scan error: %v", err)
			continue
		}
		boards = append(boards, b)
	}
	if boards == nil {
		boards = []Board{}
	}
	json.NewEncoder(w).Encode(boards)
}

func messagesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		boardID := r.URL.Query().Get("board_id")
		var rows *sql.Rows
		var err error
		if boardID != "" {
			rows, err = db.Query("SELECT id, board_id, author, subject, body, created_at FROM messages WHERE board_id = $1 ORDER BY created_at DESC", boardID)
		} else {
			rows, err = db.Query("SELECT id, board_id, author, subject, body, created_at FROM messages ORDER BY created_at DESC")
		}
		if err != nil {
			log.Printf("messagesHandler GET query error: %v", err)
			http.Error(w, `{"error":"failed to retrieve messages"}`, http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		var result []Message
		for rows.Next() {
			var m Message
			if err := rows.Scan(&m.ID, &m.BoardID, &m.Author, &m.Subject, &m.Body, &m.CreatedAt); err != nil {
				log.Printf("messagesHandler GET scan error: %v", err)
				continue
			}
			result = append(result, m)
		}
		if result == nil {
			result = []Message{}
		}
		json.NewEncoder(w).Encode(result)

	case http.MethodPost:
		userID, ok := r.Context().Value(ctxUserID).(string)
		if !ok || userID == "" {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}

		var m Message
		if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
			log.Printf("messagesHandler POST decode error: %v", err)
			http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
			return
		}
		
		// For authenticated users, set Author from context (UserID)
		m.Author = userID 

		m.ID = uuid.New().String()
		m.CreatedAt = time.Now().UTC().Format(time.RFC3339)
		_, err := db.Exec(
			"INSERT INTO messages (id, board_id, author, subject, body, created_at) VALUES ($1, $2, $3, $4, $5, $6)",
			m.ID, m.BoardID, m.Author, m.Subject, m.Body, m.CreatedAt,
		)
		if err != nil {
			log.Printf("messagesHandler POST db exec error: %v", err)
			http.Error(w, `{"error":"failed to save message"}`, http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(m)
	default:
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
	}
}

func fileAreasHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method == http.MethodGet {
		rows, err := db.Query("SELECT id, board_id, name, description, created_at FROM file_areas ORDER BY created_at DESC")
		if err != nil {
			log.Printf("fileAreasHandler GET query error: %v", err)
			http.Error(w, `{"error":"failed to retrieve file areas"}`, http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		var areas []FileArea
		for rows.Next() {
			var fa FileArea
			if err := rows.Scan(&fa.ID, &fa.BoardID, &fa.Name, &fa.Description, &fa.CreatedAt); err != nil {
				log.Printf("fileAreasHandler GET scan error: %v", err)
				continue
			}
			fa.FileCount = 0 // Placeholder, actual count would require another query
			areas = append(areas, fa)
		}
		if areas == nil {
			areas = []FileArea{}
		}
		json.NewEncoder(w).Encode(areas)
		return
	}
	if r.Method == http.MethodPost {
		userID, ok := r.Context().Value(ctxUserID).(string)
		if !ok || userID == "" {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}

		var fa FileArea
		if err := json.NewDecoder(r.Body).Decode(&fa); err != nil {
			log.Printf("fileAreasHandler POST decode error: %v", err)
			http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
			return
		}
		fa.ID = uuid.New().String()
		fa.CreatedAt = time.Now().UTC().Format(time.RFC3339)
		// Optionally associate file area with user, but current schema doesn't directly support it. Storing user ID might require a new column.
		_, err := db.Exec(
			"INSERT INTO file_areas (id, board_id, name, description, created_at) VALUES ($1, $2, $3, $4, $5)",
			fa.ID, fa.BoardID, fa.Name, fa.Description, fa.CreatedAt,
		)
		if err != nil {
			log.Printf("fileAreasHandler POST db exec error: %v", err)
			http.Error(w, `{"error":"failed to save file area"}`, http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(fa)
		return
	}
	http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
}

// ── Main server setup ───────────────────────────────────────────────────────

func main() {
	log.Println("Starting UltimaBBS backend...")

	// Load JWT secret
	jwtSecret = []byte("ultimabbs-dev-secret-change-me")
	if s := os.Getenv("JWT_SECRET"); s != "" {
		jwtSecret = []byte(s)
		log.Println("JWT_SECRET loaded from environment.")
	} else {
		log.Println("Using default JWT_SECRET. Consider setting JWT_SECRET environment variable.")
	}

	// Connect to DB
	var err error
	db, err = openDB()
	if err != nil {
		log.Fatalf("DB connection error: %v", err)
	}
	defer db.Close()

	// Ping DB and seed if necessary
	for i := 0; i < 5; i++ {
		if err = db.Ping(); err == nil {
			log.Println("DB Connected successfully.")
			seedDB()
			break
		}
		log.Printf("DB Ping attempt %d failed: %v. Retrying in 2s...", i+1, err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatalf("Failed to connect to DB after multiple attempts: %v", err)
	}

	// Setup router
	mux := http.NewServeMux()

	// Public endpoints
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/api/boards", boardsHandler)

	// Auth endpoints
	mux.HandleFunc("/api/auth/register", registerHandler)
	mux.HandleFunc("/api/auth/login", loginHandler)

	// Protected endpoints: apply auth middleware
	mux.HandleFunc("/api/auth/me", authMiddleware(meHandler))

	// For messages, GET is public, POST is protected
	mux.HandleFunc("/api/messages", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			authMiddleware(messagesHandler)(w, r) // Apply auth for POST
		} else {
			messagesHandler(w, r) // Allow GET publicly
		}
	})

	// For file areas, GET is public, POST is protected
	mux.HandleFunc("/api/file-areas", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			authMiddleware(fileAreasHandler)(w, r) // Apply auth for POST
		} else {
			fileAreasHandler(w, r) // Allow GET publicly
		}
	})

	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte("WebSocket endpoint — not yet implemented"))
	})

	// Apply CORS middleware to the entire application
	handler := corsMiddleware(mux)

	port := ":8080"
	log.Printf("Starting UltimaBBS backend with JWT on %s", port)
	if err := http.ListenAndServe(port, handler); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

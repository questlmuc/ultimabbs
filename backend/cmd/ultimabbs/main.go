package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/lib/pq"
	"github.com/google/uuid"
)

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

var db *sql.DB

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
		_, err := db.Exec("INSERT INTO boards (id, name, description, board_type) VALUES ($1, $2, $3, $4)", b.ID, b.Name, b.Description, b.Type)
		if err != nil {
			log.Printf("seed board %s: %v", b.Name, err)
		}
	}
	log.Println("seedDB: boards seeded")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	dbStatus := "not initialized"
	if db != nil {
		if err := db.Ping(); err != nil {
			dbStatus = "disconnected"
		} else {
			dbStatus = "connected"
		}
	}

	statusMap := map[string]string{
		"status":  "ok",
		"service": "ultimabbs",
		"db":      dbStatus,
	}
	json.NewEncoder(w).Encode(statusMap)
}

func boardsHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, name, description, board_type FROM boards")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	var boards []Board
	for rows.Next() {
		var b Board
		if err := rows.Scan(&b.ID, &b.Name, &b.Description, &b.Type); err != nil {
			continue
		}
		boards = append(boards, b)
	}
	if boards == nil {
		boards = []Board{}
	}
	w.Header().Set("Content-Type", "application/json")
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
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		var result []Message
		for rows.Next() {
			var m Message
			if err := rows.Scan(&m.ID, &m.BoardID, &m.Author, &m.Subject, &m.Body, &m.CreatedAt); err != nil {
				continue
			}
			result = append(result, m)
		}
		if result == nil { result = []Message{} }
		json.NewEncoder(w).Encode(result)

	case http.MethodPost:
		var m Message
		if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
			http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
			return
		}
		m.ID = uuid.New().String()
		m.CreatedAt = time.Now().UTC().Format(time.RFC3339)
		_, err := db.Exec("INSERT INTO messages (id, board_id, author, subject, body, created_at) VALUES ($1, $2, $3, $4, $5, $6)", m.ID, m.BoardID, m.Author, m.Subject, m.Body, m.CreatedAt)
		if err != nil {
			http.Error(w, fmt.Sprintf("db insert error: %v", err), http.StatusInternalServerError)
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
		rows, err := db.Query("SELECT id, board_id, name, description, created_at FROM file_areas")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		var areas []FileArea
		for rows.Next() {
			var fa FileArea
			if err := rows.Scan(&fa.ID, &fa.BoardID, &fa.Name, &fa.Description, &fa.CreatedAt); err != nil {
				continue
			}
			fa.FileCount = 0
			areas = append(areas, fa)
		}
		if areas == nil { areas = []FileArea{} }
		json.NewEncoder(w).Encode(areas)
		return
	}
	if r.Method == http.MethodPost {
		var fa FileArea
		if err := json.NewDecoder(r.Body).Decode(&fa); err != nil {
			http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
			return
		}
		fa.ID = uuid.New().String()
		fa.CreatedAt = time.Now().UTC().Format(time.RFC3339)
		_, err := db.Exec("INSERT INTO file_areas (id, board_id, name, description, created_at) VALUES ($1,$2,$3,$4,$5)", fa.ID, fa.BoardID, fa.Name, fa.Description, fa.CreatedAt)
		if err != nil {
			http.Error(w, fmt.Sprintf("db insert error: %v", err), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(fa)
		return
	}
}

func wsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte("WebSocket endpoint — not yet implemented"))
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"token": "stub-jwt-token-db-mode",
		"user":  "anonymous",
	})
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "registration stub — not yet implemented",
	})
}

func main() {
	var err error
	db, err = openDB()
	if err != nil {
		log.Fatalf("DB open error: %v", err)
	}
	defer db.Close()
	
	for i := 0; i < 5; i++ {
		if err = db.Ping(); err == nil {
			break
		}
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Printf("Warning: DB Ping failed (running without db?): %v", err)
	} else {
		log.Println("DB Connected successfully.")
		seedDB()
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/api/boards", boardsHandler)
	mux.HandleFunc("/api/messages", messagesHandler)
	mux.HandleFunc("/api/file-areas", fileAreasHandler)
	mux.HandleFunc("/ws", wsHandler)
	mux.HandleFunc("/api/auth/login", loginHandler)
	mux.HandleFunc("/api/auth/register", registerHandler)

	port := ":8080"
	log.Printf("Starting UltimaBBS DB-backed backend on %s", port)
	log.Fatal(http.ListenAndServe(port, mux))
}

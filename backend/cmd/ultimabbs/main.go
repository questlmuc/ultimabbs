package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

// --- Models ---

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
	Name        string `json:"name"`
	Description string `json:"description"`
	FileCount   int    `json:"file_count"`
	CreatedAt   string `json:"created_at"`
}

// --- In-Memory Store (MVP, wird spaeter durch PostgreSQL ersetzt) ---

var (
	mu       sync.Mutex
	msgIDSeq int
	messages []Message

	fileAreasMu sync.Mutex
	faIDSeq     int
	fileAreas   []FileArea
)

func init() {
	now := time.Now().UTC().Format(time.RFC3339)
	fileAreas = []FileArea{
		{ID: "1", Name: "Uploads", Description: "Allgemeine Datei-Uploads", FileCount: 0, CreatedAt: now},
		{ID: "2", Name: "Utils", Description: "Nuetzliche Tools & Utilities", FileCount: 0, CreatedAt: now},
		{ID: "3", Name: "Games", Description: "Door Games & Demos", FileCount: 0, CreatedAt: now},
		{ID: "4", Name: "Archives", Description: "Archiv-Dateien & NFOs", FileCount: 0, CreatedAt: now},
	}
	faIDSeq = 4
}

func nextMsgID() string {
	msgIDSeq++
	return fmt.Sprintf("%d", msgIDSeq)
}

func nextFaID() string {
	faIDSeq++
	return fmt.Sprintf("%d", faIDSeq)
}

// --- Handlers ---

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "ok",
		"service": "ultimabbs",
	})
}

func wsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte("WebSocket endpoint — not yet implemented"))
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"token": "stub-jwt-token-for-anonymous-user",
		"user":  "anonymous",
	})
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "registration stub — not yet implemented",
	})
}

func boardsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	boards := []Board{
		{ID: "1", Name: "General", Description: "Allgemeines Board", Type: "local"},
		{ID: "2", Name: "Netmail", Description: "Private Nachrichten", Type: "netmail"},
		{ID: "3", Name: "EchoMail", Description: "Netzwerk-Diskussionen", Type: "echomail"},
		{ID: "4", Name: "Elite Circle", Description: "Nur fuer Elite-User", Type: "local"},
	}
	json.NewEncoder(w).Encode(boards)
}

func messagesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		boardID := r.URL.Query().Get("board_id")
		mu.Lock()
		var result []Message
		for _, m := range messages {
			if boardID == "" || m.BoardID == boardID {
				result = append(result, m)
			}
		}
		mu.Unlock()
		if result == nil {
			result = []Message{}
		}
		json.NewEncoder(w).Encode(result)

	case http.MethodPost:
		var msg Message
		if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
			http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
			return
		}
		mu.Lock()
		msg.ID = nextMsgID()
		msg.CreatedAt = time.Now().UTC().Format(time.RFC3339)
		messages = append(messages, msg)
		mu.Unlock()
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(msg)

	default:
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
	}
}

func fileAreasHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		fileAreasMu.Lock()
		result := fileAreas
		fileAreasMu.Unlock()
		json.NewEncoder(w).Encode(result)

	case http.MethodPost:
		var fa FileArea
		if err := json.NewDecoder(r.Body).Decode(&fa); err != nil {
			http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
			return
		}
		fileAreasMu.Lock()
		fa.ID = nextFaID()
		fa.FileCount = 0
		fa.CreatedAt = time.Now().UTC().Format(time.RFC3339)
		fileAreas = append(fileAreas, fa)
		fileAreasMu.Unlock()
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(fa)

	default:
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
	}
}

func onelinerHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		oneliners := []map[string]string{
			{"user": "SysOp", "text": "Welcome to UltimaBBS!", "date": "2026-02-17"},
		}
		json.NewEncoder(w).Encode(oneliners)

	case http.MethodPost:
		var entry map[string]string
		if err := json.NewDecoder(r.Body).Decode(&entry); err != nil {
			http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
			return
		}
		entry["date"] = time.Now().UTC().Format("2006-01-02")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(entry)

	default:
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
	}
}

func lastCallersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	callers := []map[string]string{
		{"user": "SysOp", "time": time.Now().UTC().Format(time.RFC3339), "node": "1"},
	}
	json.NewEncoder(w).Encode(callers)
}

func statsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	mu.Lock()
	msgCount := len(messages)
	mu.Unlock()
	fileAreasMu.Lock()
	faCount := len(fileAreas)
	fileAreasMu.Unlock()
	stats := map[string]interface{}{
		"total_users":      1,
		"total_messages":   msgCount,
		"total_boards":     4,
		"total_file_areas": faCount,
		"total_files":      0,
		"bbs_name":         "UltimaBBS",
		"version":          "0.1.0-mvp",
		"uptime":           "running",
	}
	json.NewEncoder(w).Encode(stats)
}

// --- Main ---

func main() {
	mux := http.NewServeMux()

	// Core
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/ws", wsHandler)

	// Auth
	mux.HandleFunc("/api/auth/login", loginHandler)
	mux.HandleFunc("/api/auth/register", registerHandler)

	// Boards & Messages
	mux.HandleFunc("/api/boards", boardsHandler)
	mux.HandleFunc("/api/messages", messagesHandler)

	// File Areas
	mux.HandleFunc("/api/file-areas", fileAreasHandler)

	// Community
	mux.HandleFunc("/api/oneliners", onelinerHandler)
	mux.HandleFunc("/api/last-callers", lastCallersHandler)
	mux.HandleFunc("/api/stats", statsHandler)

	port := ":8080"
	fmt.Println("==============================================")
	fmt.Println("  _   _ _ _   _                 ____  ____  ____  ")
	fmt.Println(" | | | | | |_(_)_ __ ___   __ _| __ )| __ )/ ___| ")
	fmt.Println(" | | | | | __| | '_ ` _ \\ / _` |  _ \\|  _ \\\\___ \\ ")
	fmt.Println(" | |_| | | |_| | | | | | | (_| | |_) | |_) |___) |")
	fmt.Println("  \\___/|_|\\__|_|_| |_| |_|\\__,_|____/|____/|____/ ")
	fmt.Println("==============================================")
	fmt.Printf("  Backend v0.1.0-mvp starting on %s\n", port)
	fmt.Println("==============================================")

	log.Fatal(http.ListenAndServe(port, mux))
}

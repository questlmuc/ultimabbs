#!/usr/bin/env bash
set -euo pipefail
ROOT="${1:-/Users/thomasschuetz/.openclaw/workspace/projects/ultimabbs}"

BACKEND="$ROOT/backend"

cat > "$BACKEND/cmd/ultimabbs/main.go" <<'GO'
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": "ultimabbs"})
	})
	port := ":8080"
	fmt.Printf("[backend] Serving on %s\n", port)
	log.Fatal(http.ListenAndServe(port, mux))
}
GO

echo DONE_STEP4

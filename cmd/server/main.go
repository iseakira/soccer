package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

var storiesDir = filepath.Join("data", "stories")

func main() {
	port := "8080"

	mux := http.NewServeMux()
	mux.HandleFunc("/api/matches", handleMatches)
	mux.HandleFunc("/api/matches/", handleMatch)

	handler := cors(mux)

	fmt.Printf("Server starting on :%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}

// cors wraps a handler to allow cross-origin requests from the Next.js dev server.
func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(204)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type matchSummary struct {
	MatchID     int    `json:"matchId"`
	Competition string `json:"competition"`
	Stage       string `json:"stage"`
	Date        string `json:"date"`
	Home        struct {
		Name  string `json:"name"`
		Code  string `json:"code"`
		Score int    `json:"score"`
	} `json:"home"`
	Away struct {
		Name  string `json:"name"`
		Code  string `json:"code"`
		Score int    `json:"score"`
	} `json:"away"`
}

// GET /api/matches — list available match stories
func handleMatches(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", 405)
		return
	}

	entries, err := os.ReadDir(storiesDir)
	if err != nil {
		http.Error(w, "No stories found", 404)
		return
	}

	var summaries []matchSummary
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(storiesDir, e.Name()))
		if err != nil {
			continue
		}
		var s matchSummary
		if err := json.Unmarshal(data, &s); err != nil {
			continue
		}
		summaries = append(summaries, s)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(summaries)
}

// GET /api/matches/{id} — full MatchStory JSON
func handleMatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", 405)
		return
	}

	// Extract match ID from path: /api/matches/8658
	id := strings.TrimPrefix(r.URL.Path, "/api/matches/")
	if id == "" {
		http.Error(w, "Match ID required", 400)
		return
	}

	// Sanitize: only allow digits
	for _, c := range id {
		if c < '0' || c > '9' {
			http.Error(w, "Invalid match ID", 400)
			return
		}
	}

	path := filepath.Join(storiesDir, id+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		http.Error(w, "Match not found", 404)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

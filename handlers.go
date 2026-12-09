package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
)

type Server struct {
	store      *Store
	fileServer http.Handler
}

type shortenRequest struct {
	URL string `json:"url"`
}

func requestBaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

func (srv *Server) shortenHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req shortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	parsed, err := url.ParseRequestURI(req.URL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		http.Error(w, "please provide a valid http or https URL", http.StatusBadRequest)
		return
	}

	code, err := srv.store.Shorten(req.URL)
	if err != nil {
		http.Error(w, "failed to shorten url", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"code":      code,
		"short_url": requestBaseURL(r) + "/" + code,
	})
}

func (srv *Server) rootOrRedirectHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Serve embedded frontend assets for "/" and static files
	switch r.URL.Path {
	case "/", "/styles.css", "/app.js":
		srv.fileServer.ServeHTTP(w, r)
		return
	}

	code := strings.TrimPrefix(r.URL.Path, "/")
	original, ok := srv.store.Resolve(code)
	if !ok {
		http.NotFound(w, r)
		return
	}

	http.Redirect(w, r, original, http.StatusFound)
}

func (srv *Server) statsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	code := strings.TrimPrefix(r.URL.Path, "/stats/")
	if code == "" {
		http.NotFound(w, r)
		return
	}

	stats, ok := srv.store.GetStats(code)
	if !ok {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}
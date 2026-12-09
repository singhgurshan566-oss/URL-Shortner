package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"
)

//go:embed static/*
var staticFS embed.FS

func main() {
	store := NewStore()
	subFS, err := fs.Sub(staticFS, "static")
	if err != nil {
		log.Fatal(err)
	}

	srv := &Server{
		store:      store,
		fileServer: http.FileServer(http.FS(subFS)),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/shorten", srv.shortenHandler)
	mux.HandleFunc("/stats/", srv.statsHandler)
	mux.HandleFunc("/", srv.rootOrRedirectHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	httpSrv := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("URL shortener running on :%s", port)
	log.Fatal(httpSrv.ListenAndServe())
}
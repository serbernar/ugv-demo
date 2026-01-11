package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"ugv-pet/server-go/internal/httpapi"
	"ugv-pet/server-go/internal/store"
)

func main() {
	addr := getenv("ADDR", ":8080")

	st := store.NewMemoryStore()
	svc := httpapi.NewService(st)
	router := httpapi.NewRouter(svc)

	srv := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("UGV server listening on %s", addr)
	log.Fatal(srv.ListenAndServe())
}

func getenv(k, def string) string {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	return v
}

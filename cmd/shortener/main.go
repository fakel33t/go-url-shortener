package main

import (
	"log"
	"net/http"
	"shortener/internal/app"
	"time"
)

func main() {
	server := &http.Server{Addr: ":8080", Handler: app.New("http://localhost:8080"), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second}
	log.Println("Server listening on http://localhost:8080")
	log.Fatal(server.ListenAndServe())
}

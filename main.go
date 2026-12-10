package main

import (
	"log"
	"net/http"
	"os"

	"holdem/internal/handler"
	"holdem/internal/store"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := handler.NewServer(os.Stdout, store.NewStatsStore())
	addr := ":" + port
	log.SetOutput(os.Stdout)
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)
	log.Printf("Texas Hold'em win probability server listening on %s (POST /winprob, GET /stats, GET /health)", addr)
	if err := http.ListenAndServe(addr, srv.Routes()); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}

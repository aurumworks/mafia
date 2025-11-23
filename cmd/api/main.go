package main

import (
	"log"
	"mafia/internal/api/router"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading")
	}

	port := os.Getenv("API_PORT")

	sMux := router.Router()

	server := &http.Server{
		Addr:         port,
		Handler:      sMux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	server.ListenAndServe()
}

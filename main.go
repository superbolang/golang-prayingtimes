package main

import (
	"fmt"
	"golang-pray/handler"
	"log"
	"net/http"

	"github.com/joho/godotenv"
)

func init() {
	// Try to load .env, but don't freak out if it's missing
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found; using system environment variables")
	}
}

func main() {
	// Mux
	mux := http.NewServeMux()

	// Serve static file
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	// Routing
	mux.HandleFunc("/", handler.Home)
	mux.HandleFunc("/search", handler.Search)

	fmt.Println("Server running at localhost:8080")

	server := http.Server{
		Addr:    "localhost:8080",
		Handler: mux,
	}

	if err := server.ListenAndServe(); err != nil {
		panic(err)
	}
}

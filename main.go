package main

import (
	"fmt"
	"golang-webprayer/handler"
	"net/http"
)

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

package main

import (
	"fmt"
	"golang-pray/handler"
	"net/http"
	"os"
	"strings"

	"github.com/spf13/viper"
)

func main() {
	// Env config
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if _, err := os.Stat(".env"); err == nil {
		viper.SetConfigFile(".env")
		_ = viper.ReadInConfig()
	}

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

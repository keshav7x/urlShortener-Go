package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Keshav7x/shortLy/internal/core"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("HOME HANDLER:", r.Method, r.URL.Path)
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Write([]byte("Welcome to Zylo"))
}

func main() {
	mux := http.NewServeMux()
	store := core.NewURLStore()
	handlers := core.NewURLHandlers(store)

	mux.HandleFunc("GET /{$}", homeHandler)
	mux.HandleFunc("POST /shorten", handlers.ShortenHandler)
	mux.HandleFunc("GET /{code}", handlers.Redirect)

	fmt.Println("Server is listening at port 8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}

package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/joho/godotenv"
)


func WriteJSON(w http.ResponseWriter, status int, v any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	return json.NewEncoder(w).Encode(v)
}

type APIFunc func(http.ResponseWriter, *http.Request) error

type APIError struct {
	Error string
}

func makeHTTPHandleFunc(f APIFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := f(w, r); err != nil {
			WriteJSON(w, http.StatusBadRequest, APIError{Error: err.Error()})
		}
	}
}

func main() {
	err := godotenv.Load()

	if err != nil {
		log.Fatal("Error loading .env")
	}

	db := NewPostgresStore()
	defer db.db.Close()

	srv := &APIServer {
		listenAddr: ":8080",
		store:			db,
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /accounts/", makeHTTPHandleFunc(srv.handleListAccount))
	mux.HandleFunc("POST /accounts/", makeHTTPHandleFunc(srv.handleCreateAccount))
	mux.HandleFunc("GET /accounts/{AccountId}", makeHTTPHandleFunc(srv.handleGetAccount))
	mux.HandleFunc("DELETE /accounts/{AccountId}", makeHTTPHandleFunc(srv.handleDeleteAccount))

	log.Println("Server is running on port", srv.listenAddr)
	http.ListenAndServe(srv.listenAddr, mux)
}

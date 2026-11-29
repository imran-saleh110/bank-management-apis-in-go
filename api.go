package main

import (
	"encoding/json"
	"log"
	"net/http"
)


func WriteJSON(w http.ResponseWriter, status int, v any) error {
	w.WriteHeader(status)
	w.Header().Set("Content-Type", "application/json")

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


type APIServer struct {
	listenAddr string
}


func (s *APIServer) handleAccount(w http.ResponseWriter, r *http.Request) error {
	WriteJSON(w, http.StatusOK, "Hello, Sailor")
	return nil
}

func (s *APIServer) handleGetAccount(w http.ResponseWriter, r *http.Request) error {
	WriteJSON(w, http.StatusOK, "Getting account...")
	return nil
}

func (s *APIServer) handleCreateAccount(w http.ResponseWriter, r *http.Request) error {
	WriteJSON(w, http.StatusOK, "Creating account...")
	return nil
}

func (s *APIServer) handleDeleteAccount(w http.ResponseWriter, r *http.Request) error {
	WriteJSON(w, http.StatusOK, "Deleting account...")
	return nil
}


func main() {
	srv := &APIServer {
		listenAddr: ":8080",
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /accounts/", makeHTTPHandleFunc(srv.handleAccount))
	mux.HandleFunc("GET /accounts/{AccountId}", makeHTTPHandleFunc(srv.handleGetAccount))
	mux.HandleFunc("POST /accounts/{AccountId}", makeHTTPHandleFunc(srv.handleCreateAccount))
	mux.HandleFunc("DELETE /accounts/{AccountId}", makeHTTPHandleFunc(srv.handleDeleteAccount))

	log.Println("Server is starting...")
	http.ListenAndServe(srv.listenAddr, mux)
}

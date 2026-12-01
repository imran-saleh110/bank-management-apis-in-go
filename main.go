package main

import (
	"encoding/json"
	"log"
	"net/http"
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


type APIServer struct {
	listenAddr string
	store 		 Storage
}


func (s *APIServer) handleListAccount(w http.ResponseWriter, r *http.Request) error {
	WriteJSON(w, http.StatusOK, "Getting all accounts...")
	return nil
}

func (s *APIServer) handleGetAccount(w http.ResponseWriter, r *http.Request) error {
	//
	// AccountID := r.PathValue("AccountId")
	// check if the account exists in database and return it
	//
	return WriteJSON(w, http.StatusOK, "No Database yet")
}

func (s *APIServer) handleCreateAccount(w http.ResponseWriter, r *http.Request) error {
	userName := &CreateAccount{}
	err := json.NewDecoder(r.Body).Decode(userName)

	if err != nil {
		return WriteJSON(w, http.StatusBadRequest, err)
	}

	if userName.FirstName == "" || userName.LastName == "" {
		return WriteJSON(w, http.StatusBadRequest, "Enter your fullname.")
	}

	account := NewAccount(userName.FirstName, userName.LastName)
	return WriteJSON(w, http.StatusOK, account)
}

func (s *APIServer) handleDeleteAccount(w http.ResponseWriter, r *http.Request) error {
	WriteJSON(w, http.StatusOK, "Deleting account...")
	return nil
}


func main() {
	db := NewMemoryStore()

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

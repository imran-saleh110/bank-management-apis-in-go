package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"uuid"
)

type APIServer struct {
	listenAddr string
	store      Storage
}

func (s *APIServer) handleListAccount(w http.ResponseWriter, r *http.Request) error {
	accounts, err := s.store.GetAccount()
	if err != nil {
		WriteJSON(w, http.StatusConflict, err)
	}

	WriteJSON(w, http.StatusOK, accounts)
	return err
}

func (s *APIServer) handleGetAccount(w http.ResponseWriter, r *http.Request) error {
  StringID := r.PathValue("AccountId")
	AccountID, err := strconv.Atoi(StringID)
	if err != nil {
		return WriteJSON(w, http.StatusConflict, "Failed to parse account id")
	}

	account, err := s.store.GetAccountByID(int64(AccountID))
	if err != nil {
		return WriteJSON(w, http.StatusBadRequest, err)
	}

	return WriteJSON(w, http.StatusOK, account)
}

func (s *APIServer) handleCreateAccount(w http.ResponseWriter, r *http.Request) error {
	userName := &AccountNameReciever{}
	err := json.NewDecoder(r.Body).Decode(userName)

	if err != nil {
		return WriteJSON(w, http.StatusBadRequest, err)
	}

	if userName.FirstName == "" || userName.LastName == "" {
		return WriteJSON(w, http.StatusBadRequest, "Enter Your Full Name")
	}

	account := NewAccount(userName.FirstName, userName.LastName)
	account.Number = uuid.New().String()

	err = s.store.CreateAccount(account)

	if err != nil {
		return WriteJSON(w, http.StatusBadRequest, err)
	}

	return WriteJSON(w, http.StatusOK, account)
}

func (s *APIServer) handleDeleteAccount(w http.ResponseWriter, r *http.Request) error {
  StringID := r.PathValue("AccountId")
	AccountID, err := strconv.Atoi(StringID)
	if err != nil {
		return WriteJSON(w, http.StatusConflict, "Failed to parse account id")
	}

	err = s.store.DeleteAccount(int64(AccountID))
	if err != nil {
		return WriteJSON(w, http.StatusBadRequest, err)
	}

	return WriteJSON(w, http.StatusOK, "Account Was Deleted")
}

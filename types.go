package main

import (
	"math/rand/v2"
	"uuid"
)

type Account struct {
	ID        int64  `json:"id"`
	FirstName string `json:"firstname"`
	LastName  string `json:"lastname"`
	Number    string `json:"number"`
	Balance   int64  `json:"balance"`
}

type AccountIDReciever struct {
	ID int64 `json:"id"`
}

type AccountNameReciever struct {
	FirstName string `json:"firstname"`
	LastName  string `json:"lastname"`
}

func NewAccount(firstName, lastName string) *Account {
	return &Account{
		ID:        int64(rand.IntN(100000)),
		FirstName: firstName,
		LastName:  lastName,
		Number:    uuid.Max().String(),
	}
}

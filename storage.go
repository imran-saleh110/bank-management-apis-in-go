package main

import "errors"


type Storage interface {
	CreateAccount(*Account) error
	DeleteAccount(int64) error
	UpdateAccount(*Account) error
	GetAccountByID(int64) (*Account, error)
}

type MemoryStore struct {
	db		map[int64]*Account
}


func NewMemoryStore() *MemoryStore {
	m := make(map[int64]*Account)

	return &MemoryStore{
		db: m,
	}
}


func (ms *MemoryStore) CreateAccount(a *Account) error {
	ms.db[a.ID] = a

	//
	// For now this stays nil, later performing operations on db may fail.
	// We will need it then.
	//
	return nil
}


func (ms *MemoryStore) DeleteAccount(id int64) error {
	delete(ms.db, id)
	
	//
	// For now this stays nil, later performing operations on db may fail.
	// We will need it then.
	//
	return nil
}


func (ms *MemoryStore) UpdateAccount(a *Account) error {
	if ms.db[a.ID] == nil {
		return errors.New("No Such Account Exists in the db")
	}

	ms.db[a.ID] = a
	return nil
}


func (ms *MemoryStore) GetAccountByID(id int64) (*Account, error) {
	if ms.db[id] == nil {
		return nil, errors.New("Account with that ID Does Not Exist")
	}

	return ms.db[id], nil
}

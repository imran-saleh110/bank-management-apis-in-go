package main


type Storage interface {
	CreateAccount(*Account) error
	DeleteAccount(int) error
	UpdateAccount(*Account) error
	GetAccountByID(int) (*Account, error)
}

type MemoryStore struct {
	db		map[string]*Account
}


func NewMemoryStore() *MemoryStore {
	m := make(map[string]*Account)

	return &MemoryStore{
		db: m,
	}
}


func (ms *MemoryStore) CreateAccount(a *Account) error {
	return nil
}


func (ms *MemoryStore) DeleteAccount(id int) error {
	return nil
}


func (ms *MemoryStore) UpdateAccount(a *Account) error {
	return nil
}


func (ms *MemoryStore) GetAccountByID(id int) (*Account, error) {
	return nil, nil
}

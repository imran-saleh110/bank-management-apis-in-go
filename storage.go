package main

import (
	"log"
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

type Storage interface {
	CreateAccount(*Account) error
	DeleteAccount(int64) error
	UpdateAccount(*Account) error
	GetAccountByID(int64) (*Account, error)
}

type PostgresStore struct {
	db *pgx.Conn
}

func NewPostgresStore() *PostgresStore {
	connstr := "postgresql://imran:postgres@localhost:5432/gobank"
	conn, err := pgx.Connect(context.Background(), connstr)  // TODO: Replace connstr with os.Getenv("DATABASE_URL") later
	if err != nil {
		log.Fatal("Unable to create connection to database: ", err)
	}
	defer conn.Close(context.Background())

	// Verify that the database is reachable
	err = conn.Ping(context.Background())
	if err != nil {
		log.Fatal("Unable to connect to database: ", err)
	}

	log.Println("Connected to PostgreSql!")

	return &PostgresStore{
		db: conn,
	}
}

func (pg *PostgresStore) CreateAccount(a *Account) error {
	return nil
}

func (pg *PostgresStore) DeleteAccount(id int64) error {
	return nil
}

func (pg *PostgresStore) UpdateAccount(a *Account) error {
	return nil
}

func (pg *PostgresStore) GetAccountByID(id int64) (*Account, error) {
	return nil, nil
}


// TODO: To be depricated after replacing them with PostgresStore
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

package main

import (
	"log"
	"context"
	_"errors"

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
	_, err := pg.db.Exec(context.Background(), "INSERT INTO accounts (firstname, lastname, number, balance) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING", a.FirstName, a.LastName, a.Number, a.Balance)

	return err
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

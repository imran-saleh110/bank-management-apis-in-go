package main

import (
	"context"
	_ "errors"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage interface {
	CreateAccount(*Account) error
	DeleteAccount(int64) error
	UpdateAccount(*Account) error
	GetAccountByID(int64) (*Account, error)
}

type PostgresStore struct {
	db *pgxpool.Pool
}

func NewPostgresStore() *PostgresStore {
	connstr := "postgresql://imran:postgres@localhost:5432/gobank"
	pool, err := pgxpool.New(context.Background(), connstr)  // TODO: Replace connstr with os.Getenv("DATABASE_URL") later
	if err != nil {
		log.Fatal("Unable to create connection to database: ", err)
	}

	// Verify that the database is reachable
	err = pool.Ping(context.Background())
	if err != nil {
		log.Fatal("Unable to connect to database: ", err)
	}

	log.Println("Connected to PostgreSql!")

	return &PostgresStore{
		db: pool,
	}
}


func (pg *PostgresStore) CreateAccount(a *Account) error {
	_, err := pg.db.Exec(context.Background(), "INSERT INTO accounts (firstname, lastname, number, balance) VALUES ($1, $2, $3, $4)", a.FirstName, a.LastName, a.Number, a.Balance)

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

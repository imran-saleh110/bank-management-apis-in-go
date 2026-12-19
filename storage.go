package main

import (
	"context"
	"os"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage interface {
	CreateAccount(*Account) error
	DeleteAccount(int64) error
	UpdateAccount(*Account) error
	GetAccount() ([]*Account, error)
	GetAccountByID(int64) (*Account, error)
}

type PostgresStore struct {
	db *pgxpool.Pool
}

func NewPostgresStore() *PostgresStore {
	pool, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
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

func (pg *PostgresStore) GetAccount() ([]*Account, error) {
	rows, err := pg.db.Query(context.Background(), "SELECT * from accounts")

	accounts := []*Account{}
	for rows.Next() {
		account := NewAccount("", "")
		err := rows.Scan(&account.ID, &account.FirstName, &account.LastName, &account.Number, &account.Balance)

		if err != nil {
			return nil, err
		}

		accounts = append(accounts, account)
	}

	return accounts, err
}

func (pg *PostgresStore) CreateAccount(a *Account) error {
	query := `INSERT INTO accounts (firstname, lastname, number, balance) VALUES ($1, $2, $3, $4)`

	_, err := pg.db.Exec(context.Background(), query, a.FirstName, a.LastName, a.Number, a.Balance)
	return err
}

func (pg *PostgresStore) DeleteAccount(id int64) error {
	query := `DELETE FROM accounts WHERE id=$1`

	_, err := pg.db.Exec(context.Background(), query, id)
	return err
}

func (pg *PostgresStore) UpdateAccount(a *Account) error {
	query := `UPDATE accounts SET firstname=$1, lastname=$2, number=$3, balance=$4 WHERE id=$5`

	_, err := pg.db.Exec(context.Background(), query, a.FirstName, a.LastName, a.Number, a.Balance, a.ID)
	return err
}

func (pg *PostgresStore) GetAccountByID(id int64) (*Account, error) {
	account := NewAccount("", "")

	query := `
        SELECT id, firstname, lastname, number, balance
        FROM accounts
        WHERE id = $1
    `

	err := pg.db.QueryRow(context.Background(), query, id).Scan(
        &account.ID,
        &account.FirstName,
        &account.LastName,
        &account.Number,
        &account.Balance,
	)

	return account, err
}

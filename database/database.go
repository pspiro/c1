package database

import (
	"database/sql"
	"fmt"
	"log"
)

var Db *sql.DB

func Init() {
	// Connection parameters
	host := "localhost"
	port := 5432
	user := "postgres"
	// password := "yourpassword"
	dbname := "postgres"

	psqlInfo := fmt.Sprintf(
		"host=%s port=%d user=%s  dbname=%s sslmode=disable",
		host, port, user, dbname,
	)

	// Open connection
	var err error
	Db, err = sql.Open("postgres", psqlInfo)
	if err != nil {
		log.Fatalf("Error opening database: %v", err)
	}

	// Test connection
	err = Db.Ping()
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}

	fmt.Println("Successfully connected to Postgres!")
}

/*
CREATE TABLE accounts (
    account_id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_number VARCHAR(20) UNIQUE NOT NULL,
    owner_id VARCHAR(50) NOT NULL,
    open_date DATE NOT NULL,
    close_date DATE,
    balance NUMERIC(15, 2) NOT NULL
);
*/

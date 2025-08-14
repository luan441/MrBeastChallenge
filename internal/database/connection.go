package database

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func Connection() *sql.DB {
	conn, err := sql.Open("sqlite3", "./x.db")
	if err != nil {
		log.Fatal(err)
	}

	return conn
}

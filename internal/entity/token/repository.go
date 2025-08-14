package token

import (
	"database/sql"
	"log"
)

func Create(tx *sql.Tx, token string) int64 {
	result, err := tx.Exec(
		"INSERT INTO token_page (token) VALUES (?)",
		token,
	)
	if err != nil {
		log.Fatal(err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		log.Fatal(err)
	}

	return id
}

func HasPages(conn *sql.DB) bool {
	var count int64

	err := conn.QueryRow("SELECT COUNT(*) FROM token_page").Scan(&count)
	if err != nil {
		log.Fatal(err)
	}

	if count == 0 {
		return true
	}

	err = conn.QueryRow("SELECT COUNT(*) FROM token_page WHERE status = 0").Scan(&count)
	if err != nil {
		log.Fatal(err)
	}

	return count > 0
}

func GetNotRead(conn *sql.DB) Token {
	var token Token
	err := conn.QueryRow("SELECT * FROM token_page WHERE status = 0 LIMIT 1").Scan(&token.ID, &token.Token, &token.Status)
	if err != nil {
		log.Fatal(err)
	}

	return token
}

func MarkRead(tx *sql.Tx, id int64) {
	_, err := tx.Exec("UPDATE token_page SET status = 1 WHERE id = ?", id)
	if err != nil {
		log.Fatal(err)
	}
}

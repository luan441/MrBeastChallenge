package user

import (
	"database/sql"
	"log"
)

func Create(tx *sql.Tx, userId int, username string, name string) {
	_, err := tx.Exec(
		"INSERT INTO users (userid, username, name) VALUES (?, ?, ?)",
		userId,
		username,
		name,
	)
	if err != nil {
		log.Fatal(err)
	}
}

func Raffle(conn *sql.DB) []User {
	rows, err := conn.Query(`
		SELECT *
		FROM users
		ORDER BY RANDOM()
		LIMIT 10
	`)
	if err != nil {
		log.Fatal(err)
	}

	var users []User
	for rows.Next() {
		var u User
		if err = rows.Scan(&u.ID, &u.UserID, &u.Username, &u.Name); err != nil {
			log.Fatal(err)
		}
		users = append(users, u)
	}

	return users
}

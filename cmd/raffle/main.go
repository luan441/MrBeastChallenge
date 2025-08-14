package main

import (
	"fmt"

	"github.com/luan441/MrBeastChallenge/internal/database"
	"github.com/luan441/MrBeastChallenge/internal/entity/user"
)

func main() {
	conn := database.Connection()
	defer conn.Close()

	users := user.Raffle(conn)
	fmt.Println("The drawn were:")

	for _, u := range users {
		fmt.Printf("user: @%s, name: %s\n", u.Username, u.Name)
	}
}

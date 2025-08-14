package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/luan441/MrBeastChallenge/internal/database"
	"github.com/luan441/MrBeastChallenge/internal/dto"
	"github.com/luan441/MrBeastChallenge/internal/entity/token"
	"github.com/luan441/MrBeastChallenge/internal/entity/user"
)

func main() {
	conn := database.Connection()
	defer conn.Close()

	database.InitDatabase(conn)

	hasPage := token.HasPages(conn)
	totalPages := 0
	for hasPage {
		var t token.Token
		url := "http://localhost:3000/api/x/retweetby"
		if totalPages > 0 {
			t = token.GetNotRead(conn)
			url = url + "?token=" + t.Token
		}
		totalPages++

		resp, err := http.Get(url)
		if err != nil {
			log.Fatal(err)
		}

		if resp.StatusCode == 429 {
			time.Sleep(time.Minute)
			continue
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			log.Fatal(err)
		}
		defer resp.Body.Close()

		var ur dto.UserResponse
		err = json.Unmarshal(body, &ur)
		if err != nil {
			log.Fatal(err)
		}

		tx, err := conn.Begin()
		if err != nil {
			log.Fatal(err)
		}
		defer tx.Rollback()

		for _, u := range ur.Data {
			user.Create(tx, u.ID, u.Username, u.Name)
		}

		if ur.Meta.NextToken == "" {
			hasPage = false
		} else {
			token.Create(tx, string(ur.Meta.NextToken))
		}

		if totalPages > 0 {
			token.MarkRead(tx, t.ID)
		}

		if err = tx.Commit(); err != nil {
			log.Fatal(err)
		}
	}
}

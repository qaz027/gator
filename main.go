package main

import (
	"database/sql"
	"fmt"
	"github.com/qaz027/gator/internal/config"
	"github.com/qaz027/gator/internal/database"
	"log"
	"os"
)

import _ "github.com/lib/pq"

type state struct {
	cfg *config.Config
	db  *database.Queries
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatal(err)
	}

	dbURL := cfg.DBURL

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal(err)
	}

	dbQueries := database.New(db)

	s := state{cfg: &cfg, db: dbQueries}
	commandsNew := commands{cmds: make(map[string]func(*state, command) error)}

	commandsNew.register("login", handlerLogin)
	commandsNew.register("register", handlerRegister)
	commandsNew.register("reset", handlerReset)
	commandsNew.register("users", handlerUsers)
	commandsNew.register("agg", handlerAgg)
	commandsNew.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	commandsNew.register("feeds", handlerFeeds)
	commandsNew.register("follow", middlewareLoggedIn(handlerFollow))
	commandsNew.register("following", middlewareLoggedIn(handlerFollowing))
	commandsNew.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	commandsNew.register("browse", middlewareLoggedIn(handlerBrowse))

	if len(os.Args) < 2 {
		fmt.Println("Not enough arguments provided")
		os.Exit(1)
	}

	cmd := command{name: os.Args[1], args: os.Args[2:]}

	err = commandsNew.run(&s, cmd)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

}

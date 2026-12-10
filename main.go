package main

import (
	"os"
	"fmt"
	"database/sql"
	"github.com/ivanprogramming987/gator-bootdev/internal/config"
	"github.com/ivanprogramming987/gator-bootdev/internal/database"
	_ "github.com/lib/pq"
)

type state struct {
	cfg *config.Config
	db  *database.Queries
}

func main() {
	c, err := config.Read()
	if err != nil {
		fmt.Printf("Error: %s\n", err)
		os.Exit(1)
	}

	dbURL := c.DbUrl
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		fmt.Printf("Error: %s\n", err)
		os.Exit(1)
	}

	s := &state{cfg: &c}
	s.db = database.New(db)
	commandRegistry := commands{cmds: map[string]func(*state, command)error{},}
	commandRegistry.register("login", handlerLogin)
	commandRegistry.register("register", handlerRegister)
	commandRegistry.register("reset", handlerReset)
	commandRegistry.register("users", handlerUsers)
	commandRegistry.register("agg", handlerAgg)
	commandRegistry.register("addfeed", middlewareLoggedIn(s, handlerAddfeed))
	commandRegistry.register("feeds", handlerFeeds)
	commandRegistry.register("follow", middlewareLoggedIn(s, handlerFollow))
	commandRegistry.register("following", middlewareLoggedIn(s, handlerFollowing))
	commandRegistry.register("unfollow", middlewareLoggedIn(s, handlerUnfollow))
	commandRegistry.register("browse", middlewareLoggedIn(s, handlerBrowse))

	args := os.Args
	if len(args) < 2 {
		fmt.Println("Error: No command was passed")
		os.Exit(1)
	}

	commandName := os.Args[1]
	commandArgs := os.Args[2:]

	cmd := command{name: commandName, args: commandArgs,}
	err = commandRegistry.run(s, cmd)
	if err != nil {
		fmt.Printf("Error: %s\n", err)
		os.Exit(1)
	}
}

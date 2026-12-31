package main

import (
	"database/sql"
	"fmt"
	"os"
	"slices"

	"github.com/m4kman/blogator/internal/config"
	"github.com/m4kman/blogator/internal/database"

	_ "github.com/lib/pq"
)

type state struct {
	config *config.Config
	db     *database.Queries
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Println(err)
	}

	db, err := sql.Open("postgres", cfg.DBURL)
	if err != nil {
		fmt.Errorf("error connecting to database. error: %w", err)
		os.Exit(1)
	}

	dbQuery := database.New(db)

	s := state{
		config: &cfg,
		db:     dbQuery,
	}

	handlers := make(map[string]func(*state, command) error)

	cmds := commands{
		handlers: handlers,
	}

	allCmds := getCommands()

	args := os.Args

	if len(args) < 2 {
		fmt.Println("Not enough arguments provided.")
		os.Exit(1)
	}

	var isValidCommand bool

	for cmdName, cb := range allCmds {

		if !isValidCommand {
			isValidCommand = slices.Contains(args, cmdName)
		}

		cmds.register(cmdName, cb)
	}

	if !isValidCommand {
		fmt.Println("Incorrect command provided.")
		os.Exit(1)
	}

	userCmdName := args[:2][1]

	cmd := command{
		name: userCmdName,
		args: args[2:],
	}

	err = cmds.run(&s, cmd)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

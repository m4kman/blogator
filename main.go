package main

import (
	"fmt"
	"os"

	"github.com/m4kman/blogator/internal/config"
)

type state struct {
	config *config.Config
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Println(err)
	}

	s := state{
		config: &cfg,
	}

	handlers := make(map[string]func(*state, command) error)

	cmds := commands{
		handlers: handlers,
	}

	cmds.register("login", handleLogin)

	args := os.Args

	if len(args) < 2 {
		fmt.Println("not enough arguments provided.")
		os.Exit(1)
	}

	cmdName := args[:2][1]

	cmd := command{
		name: cmdName,
		args: args[2:],
	}

	err = cmds.run(&s, cmd)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

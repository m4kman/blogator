package main

import (
	"errors"
	"fmt"
)

func handleLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return errors.New("no username provided. usage: login m4kman")
	}

	err := s.config.SetUser(cmd.args[0])
	if err != nil {
		return err
	}

	fmt.Printf("Username has been set. New username: %s\n", cmd.args[0])

	return nil
}

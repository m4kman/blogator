package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/m4kman/blogator/internal/database"
)

func handleLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return errors.New("no username provided. usage: login m4kman")
	}

	user, err := s.db.GetUser(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}

	err = s.config.SetUser(user.Name)
	if err != nil {
		return err
	}

	fmt.Printf("Username has been set. New username: %s\n", cmd.args[0])

	return nil
}

func handleRegister(s *state, cmd command) error {
	userParams := database.CreateUserParams{
		Name:      cmd.args[0],
		ID:        uuid.New(),
		UpdatedAt: time.Now(),
		CreatedAt: time.Now(),
	}

	user, err := s.db.CreateUser(context.Background(), userParams)
	if err != nil {
		return err
	}

	err = s.config.SetUser(user.Name)
	if err != nil {
		return err
	}

	fmt.Printf("%v\n", user)

	return nil
}

func handleReset(s *state, cmd command) error {
	err := s.db.DeleteAllUsers(context.Background())
	if err != nil {
		return fmt.Errorf("failed to reset users table. err: %w", err)
	}

	fmt.Println("Deleted all users from database successfully.")

	return nil
}

func handleUsers(s *state, cmd command) error {
	users, err := s.db.GetAllUsers(context.Background())
	if err != nil {
		return err
	}

	for _, u := range users {

		if u.Name == s.config.CurrentUserName {
			fmt.Printf("* %s (current)\n", u.Name)
			continue
		}

		fmt.Printf("* %s\n", u.Name)
	}

	return nil
}

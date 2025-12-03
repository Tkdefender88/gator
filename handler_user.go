package main

import (
	"context"
	"fmt"
	"time"

	"github.com/Tkdefender88/gator/internal/database"
	"github.com/google/uuid"
)

func loginHandler(state *State, cmd Command) error {
	if len(cmd.Args) == 0 {
		return fmt.Errorf("invalid number of arguments")
	}
	name := cmd.Args[0]

	user, err := state.queries.GetUser(context.Background(), name)
	if err != nil {
		return fmt.Errorf("error logging in user: %w", err)
	}

	if err := state.config.SetUser(cmd.Args[0]); err != nil {
		return fmt.Errorf("failed to log user in: %w", err)
	}

	fmt.Printf("logged in as user: %s\n", user.Name)

	return nil
}

func registerHandler(state *State, cmd Command) error {
	if len(cmd.Args) == 0 {
		return fmt.Errorf("invalid number of arguments")
	}

	user, err := state.queries.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		Name:      cmd.Args[0],
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	})
	if err != nil {
		return fmt.Errorf("failed to register user: %w", err)
	}

	if err := state.config.SetUser(cmd.Args[0]); err != nil {
		return fmt.Errorf("failed to log user in: %w", err)
	}

	fmt.Printf("registered user %s\n", user.Name)

	return nil
}

func resetDBHandler(state *State, cmd Command) error {
	err := state.queries.ResetDB(context.Background())
	if err != nil {
		return fmt.Errorf("failed to reset database: %w", err)
	}

	fmt.Println("database cleaned")
	return nil
}

func listUsersHandler(state *State, cmd Command) error {
	users, err := state.queries.ListUsers(context.Background())
	if err != nil {
		return fmt.Errorf("failed to list users: %w", err)
	}

	fmt.Printf("users:\n")
	for _, user := range users {
		if state.config.User == user {
			fmt.Printf("\t * %s (current)\n", user)
		} else {
			fmt.Printf("\t * %s\n", user)
		}
	}

	return nil
}

func aggregateHandler(state *State, cmd Command) error {
	feed, err := fetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")
	if err != nil {
		return fmt.Errorf("failed to aggregate: %w", err)
	}

	fmt.Printf("%v+\n", feed)

	return nil
}

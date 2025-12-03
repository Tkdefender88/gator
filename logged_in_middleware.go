package main

import (
	"context"
	"fmt"

	"github.com/Tkdefender88/gator/internal/database"
)

func loggedInMiddleware(
	handler func(state *State, cmd Command, user database.User) error,
) CommandHandler {
	return func(state *State, cmd Command) error {
		user, err := state.queries.GetUser(context.Background(), state.config.User)
		if err != nil {
			return fmt.Errorf("failed to get user: %w", err)
		}

		return handler(state, cmd, user)
	}
}

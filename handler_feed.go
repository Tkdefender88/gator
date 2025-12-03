package main

import (
	"context"
	"fmt"

	"github.com/Tkdefender88/gator/internal/database"
)

func addFeedHandler(state *State, cmd Command) error {
	if len(cmd.Args) != 2 {
		return fmt.Errorf("invalid number of arguments")
	}

	user, err := state.queries.GetUser(context.Background(), state.config.User)
	if err != nil {
		return fmt.Errorf("failed to add feed: %w", err)
	}

	feed, err := state.queries.CreateFeed(context.Background(), database.CreateFeedParams{
		Name:   cmd.Args[0],
		Url:    cmd.Args[1],
		UserID: user.ID,
	})
	if err != nil {
		return fmt.Errorf("failed to add feed: %w", err)
	}

	fmt.Printf("added feed %v\n", feed)

	return nil
}

func listFeedsHandler(state *State, cmd Command) error {
	feeds, err := state.queries.ListFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("failed to list feeds: %w", err)
	}

	fmt.Printf("feeds:\n")
	for _, feed := range feeds {
		fmt.Printf("\t %s | %s | %s\n", feed.Name, feed.UserName, feed.Url)
	}

	return nil
}

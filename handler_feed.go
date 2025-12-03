package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Tkdefender88/gator/internal/database"
	"github.com/lib/pq"
)

func addFeedHandler(state *State, cmd Command, user database.User) error {
	if len(cmd.Args) != 2 {
		return fmt.Errorf("invalid number of arguments")
	}

	ctx := context.Background()

	feed, err := state.queries.CreateFeed(ctx, database.CreateFeedParams{
		Name:   cmd.Args[0],
		Url:    cmd.Args[1],
		UserID: user.ID,
	})
	if err != nil {
		return fmt.Errorf("failed to add feed: %w", err)
	}

	_, err = state.queries.CreateFeedFollow(ctx, database.CreateFeedFollowParams{
		FeedID: feed.ID,
		UserID: user.ID,
	})

	fmt.Printf("added feed %v\n", feed)

	return nil
}

func unfollowfhandler(state *State, cmd Command, user database.User) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("invalid number of arguments")
	}

	url := cmd.Args[0]

	ctx := context.Background()

	feed, err := state.queries.GetFeedByURL(ctx, url)
	if err != nil {
		return fmt.Errorf("failed to follow feed: %w", err)
	}

	err = state.queries.RemoveFeedFollow(ctx, database.RemoveFeedFollowParams{
		FeedID: feed.ID,
		UserID: user.ID,
	})
	if err != nil {
		return fmt.Errorf("failed to unfollow feed: %w", err)
	}

	fmt.Printf("%s unfollowed feed %q\n", user.Name, feed.Name)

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

func followHandler(state *State, cmd Command, user database.User) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("invalid number of arguments")
	}

	ctx := context.Background()

	url := cmd.Args[0]

	feed, err := state.queries.GetFeedByURL(ctx, url)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			fmt.Println("Feed not found try adding it first with the 'addfeed' command")
			return err
		}
		return fmt.Errorf("failed to follow feed: %w", err)
	}

	follow, err := state.queries.CreateFeedFollow(ctx, database.CreateFeedFollowParams{
		FeedID: feed.ID,
		UserID: user.ID,
	})
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) {
			if pqErr.Code == "23505" {
				fmt.Println("Feed already followed")
				return nil
			}
		}
		return fmt.Errorf("failed to follow feed: %w", err)
	}

	fmt.Printf("%s followed feed %q\n", follow.UserName, follow.FeedName)

	return nil
}

func followingHandler(state *State, cmd Command, user database.User) error {
	ctx := context.Background()

	follows, err := state.queries.GetFollowsByUser(ctx, user.ID)
	if err != nil {
		return fmt.Errorf("failed to get follows: %w", err)
	}

	for _, follow := range follows {
		fmt.Printf("%s followed feed %q\n", follow.UserName, follow.FeedName)
	}

	return nil
}

package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Tkdefender88/gator/internal/database"
	"github.com/lib/pq"
)

func scrapeFeeds(state *State) error {

	ctx := context.Background()

	feed, err := state.queries.GetNextFeedToFetch(ctx)
	if err != nil {
		return fmt.Errorf("failed to get next feed to fetch: %w", err)
	}

	if err := state.queries.MarkFeedFetched(ctx, database.MarkFeedFetchedParams{
		LastFetched: sql.NullTime{
			Time:  time.Now(),
			Valid: true,
		},
		ID: feed.ID,
	}); err != nil {
		return fmt.Errorf("failed to mark feed as fetched: %w", err)
	}

	rss, err := fetchFeed(ctx, feed.Url)
	if err != nil {
		return fmt.Errorf("failed to fetch feed: %w", err)
	}

	for _, item := range rss.Channel.Item {
		if err := savePost(ctx, state, feed, item); err != nil {
			return fmt.Errorf("failed to save post: %w", err)
		}
	}

	return nil
}

func parseRSSTime(timeStr string) (time.Time, error) {

	formats := []string{time.RFC1123Z, time.RFC3339, time.RFC822Z, time.RFC822}
	for _, format := range formats {
		t, err := time.Parse(format, timeStr)
		if err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("failed to parse time %q with common rss formats", timeStr)
}

func savePost(ctx context.Context, state *State, feed database.Feed, post RSSItem) error {
	publishedAt, err := parseRSSTime(post.PubDate)
	if err != nil {
		return fmt.Errorf("failed to parse pubdate: %w", err)
	}

	_, err = state.queries.CreatePost(ctx, database.CreatePostParams{
		Title:       post.Title,
		Url:         post.Link,
		Description: post.Description,
		PublishedAt: publishedAt,
		FeedID:      feed.ID,
	})
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) {
			if pqErr.Code == "23505" {
				fmt.Printf("post already exists")
				return nil
			}
		}
		return fmt.Errorf("failed to save post: %w", err)
	}

	fmt.Printf("saved post %s\n", post.Title)

	return nil
}

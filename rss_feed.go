package main

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"net/http"
	"time"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func (i RSSFeed) String() string {
	return fmt.Sprintf(
		"title: %s\n Link: %s\n Description: %s\n Item: %s\n",
		i.Channel.Title,
		i.Channel.Link,
		i.Channel.Description,
		i.Channel.Item,
	)
}

func (i RSSItem) String() string {
	return fmt.Sprintf(
		"\t Title: %s\n \t Link: %s\n \t Description: %s\n \t PubDate: %s\n",
		i.Title,
		i.Link,
		i.Description,
		i.PubDate,
	)
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	reqCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rssReq, err := http.NewRequestWithContext(reqCtx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch feed: %w", err)
	}

	rssReq.Header.Set("User-Agent", "gator")

	client := &http.Client{}
	RssResp, err := client.Do(rssReq)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch feed: %w", err)
	}
	defer RssResp.Body.Close()

	var rss RSSFeed

	err = xml.NewDecoder(RssResp.Body).Decode(&rss)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch feed: %w", err)
	}

	rss.Channel.Title = html.UnescapeString(rss.Channel.Title)
	rss.Channel.Description = html.UnescapeString(rss.Channel.Description)

	for i, item := range rss.Channel.Item {
		rss.Channel.Item[i].Title = html.UnescapeString(item.Title)
		rss.Channel.Item[i].Description = html.UnescapeString(item.Description)
	}

	return &rss, nil
}

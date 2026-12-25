package main

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/google/uuid"
	"github.com/qaz027/gator/internal/database"
	"time"
)

func handlerAgg(s *state, cmd command) error {

	if len(cmd.args) < 1 {
		return fmt.Errorf("need time between request argument")
	}
	timeBetweenRequests, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		fmt.Printf("error with time between requests: %v\n", err)
	}
	fmt.Printf("Collecting feeds every %v\n", timeBetweenRequests)
	ticker := time.NewTicker(timeBetweenRequests)
	for ; ; <-ticker.C {
		err = scrapeFeeds(s)
		if err != nil {
			fmt.Println(err)
		}
	}
}

func scrapeFeeds(s *state) error {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return fmt.Errorf("error with getting feed: %w", err)
	}
	err = s.db.MarkFeedFetched(context.Background(), feed.ID)
	if err != nil {
		return fmt.Errorf("error marking feed: %w", err)
	}
	fmt.Printf("Fetching... %s\n", feed.Name)
	fetched, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		return fmt.Errorf("error fetching feed: %w", err)
	}
	for _, item := range fetched.Channel.Item {
		publishedAt := sql.NullTime{}
		t, err := time.Parse(time.RFC1123, item.PubDate)
		if err == nil {
			publishedAt = sql.NullTime{Time: t, Valid: true}
		} else {
			t, err = time.Parse(time.RFC1123Z, item.PubDate)
			if err == nil {
				publishedAt = sql.NullTime{Time: t, Valid: true}
			}
		}
		postParams := database.CreatePostParams{ID: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now(), Title: item.Title, Url: item.Link, Description: sql.NullString{String: item.Description, Valid: item.Description != ""}, PublishedAt: publishedAt, FeedID: feed.ID}
		err = s.db.CreatePost(context.Background(), postParams)
		if err != nil {
			fmt.Printf("error creating post:%v\n", err)
		}
	}
	return nil
}

package main

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/qaz027/gator/internal/database"
	"time"
)

func handlerAddFeed(s *state, cmd command) error {
	if len(cmd.args) < 2 {
		return fmt.Errorf("2 arguments are required")
	}

	currUser, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return fmt.Errorf("getting current user failed: %w", err)
	}
	dbParams := database.CreateFeedParams{ID: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now(), Name: cmd.args[0], Url: cmd.args[1], UserID: currUser.ID}

	feed, err := s.db.CreateFeed(context.Background(), dbParams)
	if err != nil {
		return fmt.Errorf("feed creation failed: %w", err)
	}
	feedParams := database.CreateFeedFollowParams{ID: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now(), UserID: currUser.ID, FeedID: feed.ID}

	_, err = s.db.CreateFeedFollow(context.Background(), feedParams)
	if err != nil {
		return fmt.Errorf("undefined: follow : %w", err)
	}

	fmt.Printf("Name: %v\nID: %v\nCreated: %v\nUpdated: %v\nURL: %v\nUserID: %v\n", feed.Name, feed.ID, feed.CreatedAt, feed.UpdatedAt, feed.Url, feed.UserID)
	return nil
}

func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("error with get feeds: %w", err)
	}
	for _, f := range feeds {
		user, err := s.db.GetUserByID(context.Background(), f.UserID)
		if err != nil {
			return fmt.Errorf("issue with getting User from feed: %w", err)
		}
		fmt.Printf("%s %s %v\n", f.Name, f.Url, user.Name)
	}
	return nil
}

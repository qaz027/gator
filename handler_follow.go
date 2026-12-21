package main

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/qaz027/gator/internal/database"
	"time"
)

func handlerFollow(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("Need url as an argument")
	}
	currUser, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return fmt.Errorf("getting current user failed: %w", err)
	}

	feed, err := s.db.GetFeedByURL(context.Background(), cmd.args[0])
	if err != nil {
		return fmt.Errorf("getting URL failed: %w", err)
	}
	feedParams := database.CreateFeedFollowParams{ID: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now(), UserID: currUser.ID, FeedID: feed.ID}

	follow, err := s.db.CreateFeedFollow(context.Background(), feedParams)
	if err != nil {
		return fmt.Errorf("error with creating follow: %w", err)
	}

	fmt.Printf("%v %v\n", follow.FeedName, follow.UserName)
	return nil
}

func handlerFollowing(s *state, cmd command) error {
	currUser, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return fmt.Errorf("getting current user failed: %w", err)
	}
	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), currUser.ID)
	if err != nil {
		return fmt.Errorf("getting user's feeds failed: %w", err)
	}
	for _, f := range feeds {
		fmt.Println(f.FeedName)
	}
	return nil
}

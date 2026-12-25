package main

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/qaz027/gator/internal/database"
	"time"
)

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("need url as an argument")
	}

	feed, err := s.db.GetFeedByURL(context.Background(), cmd.args[0])
	if err != nil {
		return fmt.Errorf("getting URL failed: %w", err)
	}
	feedParams := database.CreateFeedFollowParams{ID: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now(), UserID: user.ID, FeedID: feed.ID}

	follow, err := s.db.CreateFeedFollow(context.Background(), feedParams)
	if err != nil {
		return fmt.Errorf("error with creating follow: %w", err)
	}

	fmt.Printf("%v %v\n", follow.FeedName, follow.UserName)
	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("getting user's feeds failed: %w", err)
	}
	for _, f := range feeds {
		fmt.Println(f.FeedName)
	}
	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("needs url as an argument")
	}
	feed, err := s.db.GetFeedByURL(context.Background(), cmd.args[0])
	if err != nil {
		return fmt.Errorf("error finding user feed: %w", err)
	}

	feedParams := database.DeleteFeedFollowParams{UserID: user.ID, FeedID: feed.ID}

	err = s.db.DeleteFeedFollow(context.Background(), feedParams)
	if err != nil {
		return fmt.Errorf("error with deleting feed: %w", err)
	}

	fmt.Printf("Unfollowed %s\n", cmd.args[0])
	return nil
}

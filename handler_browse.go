package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/qaz027/gator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := int32(2)
	if len(cmd.args) >= 1 {
		l, err := strconv.Atoi(cmd.args[0])
		if err == nil {
			limit = int32(l)
		}
	}

	userParams := database.GetPostsForUserParams{UserID: user.ID, Limit: limit}
	userPosts, err := s.db.GetPostsForUser(context.Background(), userParams)
	if err != nil {
		return fmt.Errorf("error getting User posts: %w", err)
	}
	for _, post := range userPosts {
		fmt.Printf("Title: %s\nURL: %s\n", post.Title, post.Url)
	}
	return nil
}

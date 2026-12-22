package main

import (
	"fmt"
	"context"
	"github.com/qaz027/gator/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return fmt.Errorf("getting current user failed: %w", err)
		}	
		return handler(s, cmd, user)
	}

}

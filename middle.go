package main

import (
	"context"
	"github.com/mirkocuchan/gator/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {

	wrappedHandler := func(s *state, cmd command) error {

		ctx := context.Background()

		userName := s.cfg.CurrentUserName

		user, err := s.db.GetUser(ctx, userName)
		if err != nil {
			return err
		}

		return handler(s, cmd, user)
	}

	return wrappedHandler
}
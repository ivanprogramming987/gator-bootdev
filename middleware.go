package main

import (
	"context"
	"github.com/ivanprogramming987/gator-bootdev/internal/database"
)

func middlewareLoggedIn(s *state, handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUsername)
	if err != nil {
		return func(s *state, cmd command) error {
			return err
		}
	}

	return func(s *state, cmd command) error {
		return handler(s, cmd, user)
	}
}

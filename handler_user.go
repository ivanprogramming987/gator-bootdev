package main

import (
	"fmt"
	"time"
	"errors"
	"context"
	"strconv"
	"github.com/google/uuid"
	"github.com/ivanprogramming987/gator-bootdev/internal/config"
	"github.com/ivanprogramming987/gator-bootdev/internal/database"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return errors.New("command login requires 1 argument (username), recieved 0")
	}

	user, err := s.db.GetUser(context.Background(), cmd.args[0])
        if err != nil {
                return err
        }

	err = s.cfg.SetUser(user.Name)
	if err != nil {
		return err
	}

	fmt.Printf("Username was set to %s\n", cmd.args[0])

	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return errors.New("command register requires 1 argument (username), recieved 0")
	}

	currentTime := time.Now()

	params := database.CreateUserParams{uuid.New(), currentTime, currentTime, cmd.args[0]}

	_, err := s.db.CreateUser(context.Background(), params)
	if err != nil {
		return err
	}
	user, err := s.db.GetUser(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}

	err = s.cfg.SetUser(user.Name)
	if err != nil {
		return err
	}

	fmt.Printf("User was set to %s\n", cmd.args[0])

	return nil
}

func handlerReset(s *state, cmd command) error {
	err := s.db.ResetUsers(context.Background())
	if err != nil {
		return err
	}

	fmt.Println("Database was reset.")

	return nil
}

func handlerUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}

	gatorconfigData, err := config.Read()
	if err != nil {
		return err
	}

	currentUsername := gatorconfigData.CurrentUsername

	for _, user := range users {
		if user.Name == currentUsername {
			fmt.Printf("* %s (current)\n", user.Name)
		} else {
			fmt.Printf("* %s\n", user.Name)
		}
	}

	return nil
}

func handlerAgg(s *state, cmd command) error {
	err := aggregate(s, "1m0s")
	return err
}

func handlerAddfeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) == 0 {
                return errors.New("command addfeed requires 2 arguments (name, url), recieved 0")
        } else if len(cmd.args) == 1 {
		return errors.New("command addfeed requires 2 arguments (name, url), recieved 1")
	}

	currentTime := time.Now()

	params := database.CreateFeedParams{uuid.New(), currentTime, currentTime, cmd.args[0], cmd.args[1], user.ID}

	feed, err := s.db.CreateFeed(context.Background(), params)
	if err != nil {
		return err
	}

	fmt.Printf("Feed created: %s\n", feed.Name)

	currentTime = time.Now()

        params2 := database.CreateFeedFollowParams{uuid.New(),
		currentTime,
		currentTime,
		uuid.NullUUID{user.ID, true},
		uuid.NullUUID{feed.ID, true},
	}
        _, err = s.db.CreateFeedFollow(context.Background(), params2)
        if err != nil {
                return err
        }

	return nil
}

func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeedData(context.Background())
	if err != nil {
		return err
	}

	fmt.Printf("Feeds:\n\n")
	for _, feed := range feeds {
		fmt.Printf("Feed name: %s\n Created by: %s\n Feed URL: %s\n\n", feed.FeedName, feed.UserName, feed.Url)
	}
	return nil
}

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) == 0 {
		return errors.New("command follow requires 1 argument (url), recieved 0")
	}

	feed, err := s.db.GetFeedByUrl(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}

	currentTime := time.Now()

	params := database.CreateFeedFollowParams{uuid.New(), currentTime, currentTime, uuid.NullUUID{user.ID, true}, uuid.NullUUID{feed.ID, true}}
	newFeedFollow, err := s.db.CreateFeedFollow(context.Background(), params)
	if err != nil {
		return err
	}

	fmt.Printf("You are now following the feed %s\n", newFeedFollow.FeedName)

	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	feedFollows, err := s.db.GetFeedFollowsForUser(context.Background(), user.Name)
	if err != nil {
		return err
	}

	fmt.Printf("%s follows:\n\n", user.Name)

	for _, follow := range feedFollows {
		fmt.Printf("-  %s\n", follow.FeedName)
	}

	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 1 {
		return errors.New("Command unfollow requires 1 argument (url), recieved 0")
	}

	s.db.DeleteFeedFollow(context.Background(), cmd.args[0])

	fmt.Printf("Feed unfollowed: %s\n", cmd.args[0])

	return nil
}

func handlerBrowse(s *state, cmd command, user database.User) error {
	var limit int64
	if len(cmd.args) == 0 {
		limit = 2
	} else {
 		var err error
		limit, err = strconv.ParseInt(cmd.args[0], 10, 32)
		if err != nil {
			return err
		}
	}

	params := database.GetPostsForUserParams{user.ID, int32(limit)}
	posts, err := s.db.GetPostsForUser(context.Background(), params)
	if err != nil {
		return err
	}

	for _, post := range posts {
		fmt.Printf("=============================\n\n%v\n\nDate of publication: %v\nURL: %v\n\n%v\n\n", post.Title.String, post.PublishedAt.Time, post.Url, post.Description.String)
	}
	fmt.Printf("=============================\n")

	return nil
}

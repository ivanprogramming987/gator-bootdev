package main

import (
	"fmt"
	"time"
	"context"
	"strings"
	"database/sql"
	"github.com/google/uuid"
	"github.com/ivanprogramming987/gator-bootdev/internal/database"
)

func scrapeFeeds(s *state) error {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		fmt.Printf("An error occurred: %v\n", err)
		return err
	}

	err = s.db.MarkFeedFetched(context.Background(), feed.ID)
	if err != nil {
		fmt.Printf("An error occurred: %v\n", err)
		return err
	}

	RSSFeed, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		fmt.Printf("An error occurred: %v\n", err)
		return err
	}

	for _, item := range RSSFeed.Channel.Item {
		currentTime := time.Now()

		parsedPubDate, err := time.Parse(time.RFC1123Z, item.PubDate)
		if err != nil {
			fmt.Printf("An error occurred: %v\n", err)
			return err
		}

		params := database.CreatePostParams{
			uuid.New(),
			currentTime,
			currentTime,
			sql.NullString{item.Title, true},
			item.Link,
			sql.NullString{item.Description, true},
			sql.NullTime{parsedPubDate, true},
			uuid.NullUUID{feed.ID, true},
		}

		_, err = s.db.CreatePost(context.Background(), params)
		if err != nil {
			if !strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
				fmt.Printf("An error occured: %v\n", err)
				return err
			}
		}
	}

	return nil
}

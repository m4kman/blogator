package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/m4kman/blogator/internal/database"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return &RSSFeed{}, err
	}

	client := &http.Client{}

	req.Header.Set("User-Agent", "blogator")

	res, err := client.Do(req)
	if err != nil {
		return &RSSFeed{}, err
	}

	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return &RSSFeed{}, err
	}

	var feed RSSFeed

	err = xml.Unmarshal(data, &feed)
	if err != nil {
		return &RSSFeed{}, err
	}

	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)
	sanitizeRSSItems(feed.Channel.Item)

	return &feed, nil
}

func sanitizeRSSItems(items []RSSItem) {
	for i, item := range items {
		items[i].Title = html.UnescapeString(item.Title)
		items[i].Description = html.UnescapeString(item.Description)
	}
}

func scrapeFeeds(s *state) {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		fmt.Println("no more feeds to fetch. exiting..")
		os.Exit(1)
	}

	now := time.Now().UTC()

	sqlNullTime := sql.NullTime{
		Valid: true,
		Time:  now,
	}

	feedFetchedParams := database.MarkFeedFetchedParams{
		LastFetchedAt: sqlNullTime,
		UpdatedAt:     now,
		ID:            feed.ID,
	}

	err = s.db.MarkFeedFetched(context.Background(), feedFetchedParams)
	if err != nil {
		fmt.Println("failed to mark feed fetched. exiting..")
		os.Exit(1)
	}

	feedData, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		fmt.Println("failed to fetch feed")
	}

	for _, f := range feedData.Channel.Item {
		now := time.Now().UTC()
		postParams := database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   now,
			UpdatedAt:   now,
			PublishedAt: parsePublishedAt(f.PubDate),
			Url:         f.Link,
			Title:       f.Title,
			Description: f.Description,
			FeedID:      feed.ID,
		}

		err = s.db.CreatePost(context.Background(), postParams)
		if err != nil {
			fmt.Errorf("error saving post. error: %w", err)
		}
	}
}

func parsePublishedAt(s string) sql.NullTime {
	layouts := []string{
		"Mon, 2 Jan 2006 15:04:05 -0700",
		"Mon, 2 Jan 2006 15:04:05 MST",
	}

	for _, layout := range layouts {
		t, err := time.Parse(layout, s)
		if err == nil {
			return sql.NullTime{Time: t.UTC(), Valid: true}
		}
	}

	return sql.NullTime{}
}

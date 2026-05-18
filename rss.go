package main

import (
	"net/http"
	"context"
	"time"
	"io"
	"errors"
	"encoding/xml"
	"html"
	"fmt"
	"github.com/google/uuid"
	"github.com/mirkocuchan/gator/internal/database"
    "database/sql"
    "log"
    "strings"
    "strconv"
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

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error){
	client := &http.Client{
		Timeout: time.Second * 10,
	}

	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil{
		return nil, err
	}
	req.Header.Set("User-Agent", "gator")

    res, err := client.Do(req)
    if err != nil {
        return nil, err
    }
    defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK{
		return nil, errors.New("status code not ok")

	}
	var rssFeed RSSFeed
	if err := xml.Unmarshal(data, &rssFeed); err != nil {
		return nil, err
	}
	rssFeed.Channel.Title =	html.UnescapeString(rssFeed.Channel.Title)
	rssFeed.Channel.Description = html.UnescapeString(rssFeed.Channel.Description)

	return &rssFeed, nil
}

func handlerAgg(s *state, cmd command) error{
	timeBetweenRequests, err := time.ParseDuration(cmd.arguments[0])
	if err != nil {
		return err
	}
	fmt.Printf("Collecting feeds every %v\n", timeBetweenRequests)

	ticker := time.NewTicker(timeBetweenRequests)
	defer ticker.Stop()

	for {
		err := scrapeFeeds(s)
		if err != nil {
			fmt.Println(err)
		}

		<-ticker.C
	}
}

func handlerAddFeed(s *state, cmd command, user database.User) error{
	if len(cmd.arguments) < 2 {
		return errors.New("feed name and url are required")
	}
	name := cmd.arguments[0]
	url := cmd.arguments[1]

	
	newUUID := uuid.New()
	createdAt := time.Now()
	updatedAt := time.Now()
	
	userID := user.ID
	
	f := database.CreateFeedParams{
		ID: newUUID,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
		Name: name,
		Url: url,
		UserID: userID,
	}
	ctx := context.Background()

	newFeed, err := s.db.CreateFeed(ctx, f)
	if err != nil{
		return err
	}
	
	feedID := newFeed.ID

	newFeedFollowID := uuid.New()
	feedFollow := database.CreateFeedFollowParams{
		ID: newFeedFollowID,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
		UserID: userID,
		FeedID: feedID,
	}
	newFeedFollow, err := s.db.CreateFeedFollow(ctx, feedFollow)
	if err != nil{
		return err
	}
	
	fmt.Printf("%+v\n", newFeed)
	fmt.Println(newFeedFollow)
	return nil
}

//func handlerFeeds(s *state, cmd command) error{
//	if len(cmd.arguments) != 0 {
//		return errors.New("feeds goes alone without other instruction")
//	}
//	ctx := context.Background()
//
//	feeds, err := s.db.GetFeeds(ctx)
//	if err != nil{
//		return err
//	}
//
//	for _, feed := range feeds{
//		feedName := feed.Name
//		feedURL := feed.Url
//		feedID := feed.ID
//		feedUserName, err := s.db.GetUserName(ctx, feedID)
//		
//		if err != nil{
//			return err
//		}
//		fmt.Printf("%v\n %v\n %v\n", feedName, feedURL, feedUserName)
//		fmt.Println(feed)
//	}
//	return nil
//}

func handlerFeeds(s *state, cmd command) error{
	if len(cmd.arguments) != 0 {
		return errors.New("feeds goes alone without other instruction")
	}
	ctx := context.Background()
	feedInfoRows, err := s.db.GetFeedInfo(ctx)

	if err != nil{
		return err
	}
	for _, row := range feedInfoRows{
		fmt.Printf("%v\n", row)
	}
	return nil
}

func handlerFollow(s *state, cmd command, user database.User) error{
	if len(cmd.arguments) < 1 {
		return errors.New("no url provided")
	}
	url := cmd.arguments[0]
	
	newUUID := uuid.New()
	createdAt := time.Now()
	updatedAt := time.Now()
	
	ctx := context.Background()
	userID := user.ID

	feed, err := s.db.GetFeed(ctx, url)
	if err != nil{
		return err
	}

	feedID := feed.ID

	ffollow := database.CreateFeedFollowParams{
		ID: newUUID,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
		UserID: userID,
		FeedID: feedID,
	}
	newFeedFollow, err := s.db.CreateFeedFollow(ctx, ffollow)
	if err != nil{
		return err
	}
	fmt.Printf("%s is now following %s\n", newFeedFollow.UserName, newFeedFollow.FeedName,)
	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error{
	ctx := context.Background()
	
	userID := user.ID

	feedFollowsForUser, err := s.db.GetFeedFollowsForUser(ctx, userID)
	if err != nil{
		return err
	}
	for _, row := range feedFollowsForUser{
		fmt.Printf("%v\n", row.FeedName)
	}
	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error{
	if len(cmd.arguments) < 1 {
		return errors.New("no url provided")
	}
	userID := user.ID

	ctx := context.Background()
	url := cmd.arguments[0]
	feed, err := s.db.GetFeed(ctx, url) 
	if err != nil {
		return err
	}
	feedID := feed.ID
	deleteFFParams := database.DeleteFeedFollowParams{
		UserID: userID,
		FeedID: feedID,
	}

	s.db.DeleteFeedFollow(ctx, deleteFFParams)
	return nil
}

func scrapeFeeds(s *state) error{
	ctx := context.Background()
	nextFeed, err := s.db.GetNextFeedToFetch(ctx)
	if err != nil{
		return err
	}

	err = s.db.MarkFeedFetched(ctx, nextFeed.ID)
	if err != nil{
		return err
	}
	fmt.Printf("Fetching feed: %s\n", nextFeed.Name)
	rssFeed, err := fetchFeed(ctx, nextFeed.Url)
	if err != nil{
		return err
	}
	
	for _, feed := range rssFeed.Channel.Item{
		newUUID := uuid.New()
		created_at := time.Now()
		updated_at := time.Now()

		publishedAt := sql.NullTime{}
		if t, err := time.Parse(time.RFC1123Z, feed.PubDate); err == nil {
			publishedAt = sql.NullTime{
				Time:  t,
				Valid: true,
			}
		}
		
		postToCreate := database.CreatePostParams{
			ID: newUUID,
			CreatedAt: created_at,
			UpdatedAt: updated_at,
			Title: feed.Title,
			Url: feed.Link,
			Description: sql.NullString{String: feed.Description, Valid: true,},
			PublishedAt: publishedAt,
			FeedID: nextFeed.ID,
		}
		_, err := s.db.CreatePost(ctx, postToCreate)
		if err != nil {
			if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
				continue
			}
			log.Printf("Couldn't create post: %v", err)
			continue
		}
		fmt.Printf("Saved post: %s\n", feed.Title)

	}
	log.Printf("Feed %s collected, %d posts found", nextFeed.Name, len(rssFeed.Channel.Item),)
	return nil
}

func handlerBrowse(s *state, cmd command, user database.User) error{
	limit := int32(2)

	if len(cmd.arguments) > 0 {
		parsedLimit, err := strconv.Atoi(cmd.arguments[0])
		if err != nil {
			return errors.New("limit must be a number")
		}

		limit = int32(parsedLimit)
	}

	ctx := context.Background()

	paramsForPosts := database.GetPostsForUserParams{
		UserID: user.ID,
		Limit: limit,
	}

	limitPosts, err := s.db.GetPostsForUser(ctx, paramsForPosts)
	if err != nil{
		return err
	}

	for _, post := range limitPosts{
		fmt.Printf("Title: %s\n", post.Title)
		fmt.Printf("URL: %s\n", post.Url)

		if post.Description.Valid {
			fmt.Printf("Description: %s\n", post.Description.String)
		}

		if post.PublishedAt.Valid {
			fmt.Printf("Published at: %v\n", post.PublishedAt.Time)
		}
	}
	return nil
}

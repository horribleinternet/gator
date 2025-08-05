package main

import (
	"context"
	"database/sql"
	"fmt"
	"gator/internal/config"
	"gator/internal/database"
	"gator/internal/rss"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

type state struct {
	db     *database.Queries
	config *config.Config
}

type command struct {
	name string
	args []string
}

type commands struct {
	list map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	cmdfunc, ok := c.list[cmd.name]
	if !ok {
		return fmt.Errorf("unknown command %s", cmd.name)
	}
	return cmdfunc(s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.list[name] = f
}

func parseTS(ts string) (time.Time, error) {
	return time.Parse("Mon, 02 Jan 2006 15:04:05 -0700", ts)
}

func makeNS(s string) sql.NullString {
	return sql.NullString{String: s, Valid: true}
}

func makeNTS(t time.Time) sql.NullTime {
	return sql.NullTime{Time: t, Valid: true}
}

func scrapeFeeds(s *state) error {
	next, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}
	if err = s.db.MarkFeedFetched(context.Background(), database.MarkFeedFetchedParams{UpdatedAt: time.Now(), ID: next.ID}); err != nil {
		return err
	}
	feed, err := rss.FetchFeed(context.Background(), next.Url)
	if err != nil {
		return err
	}
	//fmt.Printf("%s:\n", feed.Channel.Title)
	for _, item := range feed.Channel.Item {
		if len(strings.TrimSpace(item.Title)) == 0 {
			continue
		}
		ts, err := parseTS(item.PubDate)
		if err != nil {
			fmt.Printf("Got invalid publish time for feed %s", feed.Channel.Title)
			continue
		}
		_, err = s.db.CreatePost(context.Background(), database.CreatePostParams{ID: uuid.New(), CreatedAt: time.Now(), Title: makeNS(item.Title),
			Url: item.Link, Description: makeNS(item.Description), PublishedAt: makeNTS(ts), FeedID: next.ID})
		if err != nil {
			if !strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
				fmt.Printf("error storing post: %v\n", err)
			}
		}
	}

	return nil
}

func middlewareLoggedIn(handler func(s *state, cmd command, userid uuid.UUID) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		userid, err := s.db.GetUserID(context.Background(), s.config.CurrentUserName)
		if err != nil {
			return err
		}
		return handler(s, cmd, userid)
	}
}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("%s requires a username", cmd.name)
	}
	user, err := s.db.GetUser(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}
	if user.Name != cmd.args[0] {
		fmt.Println(user.Name, cmd.name)
		return fmt.Errorf("login not in database")
	}
	if err := s.config.SetUser(cmd.args[0]); err != nil {
		return err
	}
	fmt.Printf("User name set to %s.\n", cmd.args[0])
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("%s requires a new username", cmd.name)
	}
	newuser, err := s.db.CreateUser(context.Background(), database.CreateUserParams{ID: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now(), Name: cmd.args[0]})
	if err != nil {
		return err
	}
	if err := s.config.SetUser(newuser.Name); err != nil {
		return err
	}
	fmt.Printf("User %s added and set current\n", newuser.Name)
	fmt.Println(newuser)
	return nil
}

func handlerReset(s *state, cmd command) error {
	if err := s.db.ResetUsers(context.Background()); err != nil {
		return err
	}
	return nil
}

func handlerUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}
	for _, user := range users {
		fmt.Printf("* %s", user)
		if user == s.config.CurrentUserName {
			fmt.Printf(" (current)")
		}
		fmt.Print("\n")
	}
	return nil
}

func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("%s requires an interval to fetch", cmd.name)
	}
	timeBetweenRequests, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return err
	}
	if timeBetweenRequests == 0 {
		return fmt.Errorf("%s cannot have 0 time between requests", cmd.name)
	}
	fmt.Printf("Collecting feeds every %v\n", timeBetweenRequests)
	ticker := time.NewTicker(timeBetweenRequests)
	for ; err == nil; <-ticker.C {
		err = scrapeFeeds(s)
	}
	return err
}

func handlerAddFeed(s *state, cmd command, userid uuid.UUID) error {
	if len(cmd.args) < 2 {
		return fmt.Errorf("%s requires a feed name and url", cmd.name)
	}
	id := uuid.New()
	newfeed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{ID: id, CreatedAt: time.Now(), UpdatedAt: time.Now(), Name: cmd.args[0], Url: cmd.args[1], UserID: userid})
	if err != nil {
		return err
	}
	params := database.CreateFeedFollowParams{ID: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now(), UserID: userid, FeedID: id}
	_, err = s.db.CreateFeedFollow(context.Background(), params)
	if err != nil {
		return err
	}
	fmt.Println(newfeed)
	return nil
}

func handlerResetFeeds(s *state, cmd command) error {
	if err := s.db.ResetFeeds(context.Background()); err != nil {
		return err
	}
	return nil
}

func handleFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}
	for _, feed := range feeds {
		username := ""
		if feed.Username.Valid {
			username = feed.Username.String
		}
		fmt.Println(feed.Name, feed.Url, username)
	}
	return nil
}

func handleFollow(s *state, cmd command, userid uuid.UUID) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("%s requires a feed url to follow", cmd.name)
	}
	feedID, err := s.db.GetFeedByUrl(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}
	params := database.CreateFeedFollowParams{ID: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now(), UserID: userid, FeedID: feedID}
	created, err := s.db.CreateFeedFollow(context.Background(), params)
	if err != nil {
		return err
	}
	fmt.Println(created.FeedName, created.UserName)
	return nil
}

func handleFollowing(s *state, cmd command, userid uuid.UUID) error {
	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), userid)
	if err != nil {
		return err
	}
	for _, feed := range feeds {
		fmt.Println(feed)
	}
	return nil
}

func handleUnfollow(s *state, cmd command, userid uuid.UUID) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("%s requires a feed url to delete", cmd.name)
	}
	params := database.DeleteFeedFollowParams{Url: cmd.args[0], UserID: userid}
	return s.db.DeleteFeedFollow(context.Background(), params)
}

func handleBrowse(s *state, cmd command, userid uuid.UUID) error {
	limit := 2
	if len(cmd.args) > 0 {
		if lim, _ := strconv.Atoi(cmd.args[0]); lim > 0 {
			limit = lim
		}
	}
	posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{UserID: userid, Limit: int32(limit)})
	if err != nil {
		return err
	}
	for _, post := range posts {
		fmt.Printf("%s:\n", post.Title.String)
		fmt.Println(post.Description.String)
		fmt.Println(post.Url)
		fmt.Println()
	}
	return nil
}

func main() {
	configSet, err := config.Read()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	cstate := state{config: &configSet}
	cmds := commands{list: make(map[string]func(*state, command) error)}
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handleFeeds)
	cmds.register("follow", middlewareLoggedIn(handleFollow))
	cmds.register("following", middlewareLoggedIn(handleFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handleUnfollow))
	cmds.register("browse", middlewareLoggedIn(handleBrowse))
	cmds.register("resetfeeds", handlerResetFeeds)
	db, err := sql.Open("postgres", cstate.config.DBURL)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	dbQueries := database.New(db)
	cstate.db = dbQueries
	args := os.Args
	if len(args) < 2 {
		fmt.Println(filepath.Base(args[0]), "requires a command")
		os.Exit(1)
	}
	cmd := command{name: args[1], args: args[2:]}
	err = cmds.run(&cstate, cmd)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

}

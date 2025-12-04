package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/Tkdefender88/gator/internal/config"
	"github.com/Tkdefender88/gator/internal/database"
	_ "github.com/lib/pq"
)

type State struct {
	queries *database.Queries
	config  *config.Config
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to read config: %v\n", err)
		os.Exit(1)
	}

	db, err := sql.Open("postgres", cfg.DbURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to open database: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	queries := database.New(db)

	state := &State{
		queries: queries,
		config:  &cfg,
	}

	commands := &Commands{
		commands: make(map[string]CommandHandler),
	}
	commands.Register("login", loginHandler)
	commands.Register("register", registerHandler)
	commands.Register("reset", resetDBHandler)
	commands.Register("users", listUsersHandler)
	commands.Register("agg", aggregateHandler)
	commands.Register("addfeed", loggedInMiddleware(addFeedHandler))
	commands.Register("feeds", listFeedsHandler)
	commands.Register("follow", loggedInMiddleware(followHandler))
	commands.Register("following", loggedInMiddleware(followingHandler))
	commands.Register("unfollow", loggedInMiddleware(unfollowfhandler))
	commands.Register("browse", loggedInMiddleware(browseHandler))

	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "no command specified\n")
		os.Exit(1)
	}

	if err := commands.Run(state, Command{
		Name: args[0],
		Args: args[1:],
	}); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}

# Gator - RSS Feed Aggregator

Gator is a CLI-based RSS feed aggregator written in Go. Subscribe to and manage your favorite RSS feeds directly from the command line, with local user management and a PostgreSQL database for persistence.

> **Note:** This project was built as a guided project from [boot.dev](https://boot.dev) courses.

## Prerequisites

Before running Gator, ensure you have the following installed:

- **Go** (version 1.25.0 or higher) - [Download Go](https://golang.org/dl/)
- **PostgreSQL** (version 15 or higher) - [Download PostgreSQL](https://www.postgresql.org/download/)

## Installation

Install Gator using `go install`:

```bash
go install github.com/Tkdefender88/gator@latest
```

This will download the source code, build the binary, and place it in your `$GOPATH/bin` directory (typically `~/go/bin`). Make sure this directory is in your `PATH`.

Verify installation:

```bash
gator --help
```

## Configuration

### Set Up PostgreSQL

Start a PostgreSQL instance. If you have Docker and Docker Compose installed, you can use the provided configuration:

```bash
docker-compose up -d
```

### Create the Config File

Gator reads its configuration from `~/.gatorconfig.json`. Create this file in your home directory:

```bash
cat > ~/.gatorconfig.json << 'EOF'
{
  "db_url": "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
EOF
```

Adjust the `db_url` based on your PostgreSQL setup:
- `user`: PostgreSQL username (default: `postgres`)
- `password`: PostgreSQL password (default: `postgres`)
- `host`: Database host (default: `localhost`)
- `port`: Database port (default: `5432`)
- `database`: Database name (default: `gator`)

### Run the Program

After configuration, run Gator with a command:

```bash
gator <command> [arguments]
```

## Available Commands

### User Management

- **`login <username>`** - Log in as a user
- **`register <username>`** - Register a new user
- **`users`** - List all registered users

### Feed Management

- **`addfeed <feed_name> <feed_url>`** - Add a new RSS feed to follow
- **`feeds`** - List all available feeds
- **`follow <feed_url>`** - Follow an RSS feed
- **`following`** - List feeds you're currently following
- **`unfollow <feed_url>`** - Stop following a feed

### Feed Aggregation

- **`agg <time_between_requests>`** - Start the aggregator to fetch new posts (e.g., `agg 30s`)
- **`browse [limit]`** - View posts from feeds you follow (optional limit on number of posts)

### Database Management

- **`reset`** - Reset the database (clears all data)

## Example Usage

```bash
# Register a new user
gator register alice

# Log in
gator login alice

# Add an RSS feed
gator addfeed "TechNews" "https://example.com/feed.xml"

# Follow the feed
gator follow "https://example.com/feed.xml"

# List feeds you're following
gator following

# Start aggregating feeds (fetch every 30 seconds)
gator agg 30s

# Browse recent posts from your feeds
gator browse 10
```

## Troubleshooting

**Config file not found:** Ensure `~/.gatorconfig.json` exists and is properly formatted as JSON.

**Database connection error:** Verify PostgreSQL is running and the `db_url` in your config file is correct.

**Command not found:** Make sure `$GOPATH/bin` is in your `PATH`. You can add it with:
```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

## Development

To build from source:

```bash
git clone https://github.com/Tkdefender88/gator.git
cd gator
go build
./gator <command>
```

## License

MIT License

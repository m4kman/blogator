# gator

A CLI for following RSS feeds. Add feeds, let it scrape posts in the background, and read the latest ones in your terminal.

## What you need

- [Go](https://go.dev/doc/install)
- [Postgres](https://www.postgresql.org/download/)

## Install

```sh
go install github.com/m4kman/blogator@latest
```

This gives you a `blogator` command. If it isn't found, add `$(go env GOPATH)/bin` to your `PATH`.

## Setup

1. Create a database:

```sh
createdb gator
```

2. Create `~/.gatorconfig.json` with your own Postgres username and password:

```json
{
  "db_url": "postgres://USER:PASSWORD@localhost:5432/gator?sslmode=disable"
}
```

3. Create the tables using [goose](https://github.com/pressly/goose):

```sh
go install github.com/pressly/goose/v3/cmd/goose@latest
git clone https://github.com/m4kman/blogator.git
cd blogator
goose -dir sql/schema postgres "postgres://USER:PASSWORD@localhost:5432/gator?sslmode=disable" up
```

## Usage

```sh
blogator register bob
blogator addfeed "Hacker News" https://news.ycombinator.com/rss
blogator agg 1m       # scrapes until you stop it with Ctrl+C
blogator browse 10    # run this in another terminal
```

## Commands

| Command | What it does |
|---|---|
| `register NAME` | Create a user and log in |
| `login NAME` | Switch to another user |
| `users` | List all users |
| `addfeed NAME URL` | Add a feed and follow it |
| `feeds` | List all feeds |
| `follow URL` | Follow a feed someone already added |
| `unfollow URL` | Unfollow a feed |
| `following` | List the feeds you follow |
| `agg DURATION` | Scrape feeds on a loop, e.g. `30s`, `1m`, `1h` |
| `browse [LIMIT]` | Show the latest posts from feeds you follow (default 2) |
| `reset` | Delete all users, feeds and posts |

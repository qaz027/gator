# Gator
This is a command-line RSS feed aggregator, backed by Postgres

## Reqs
Go and Postgres - you'll need both installed to run the program

## Install
```
go install github.com/qaz027/gator@latest
```
this will build a gator program that can be run anywhere

## Config file
Create a file called `.gatorconfig.json` in your home directory. Replace `username` and `password` with your own Postgres login:

```
{"db_url":"postgres://username:password@localhost:5432/gator?sslmode=disable","current_user_name":""}
```

## Database setup

You need [goose](https://github.com/pressly/goose) to create the tables:

```
go install github.com/pressly/goose/v3/cmd/goose@latest
```

Download the repo, since the migrations are in it:

```
git clone https://github.com/qaz027/gator
```

Create the database. In `psql`:

```
CREATE DATABASE gator;
```

Then run the migrations:

```
cd gator/sql/schema
```

```
goose postgres "postgres://username:password@localhost:5432/gator" up
```


## Commands
register - registers a new user 
```
gator register <username>
```

login - switches the current user  
```
gator login <username>
```

agg - fetches the posts - need to include time between requests, Ctrl + C to exit 
```
gator agg <timeperiod like 30s>
```

addfeed - adds a feed to your account
```
gator addfeed <"feed name"> <url>
```

follow - follows feed by url
```
gator follow <url> 
```

unfollow - user unfollows feed
```
gator unfollow <url> 
```

browse - browse the feeds you're following
```
gator browse [limit number]
``` 

feeds - lists every feed in the database with url and name of the user who added 
```
gator feeds
``` 

following - lists all the feeds of the current user
```
gator following
```

users - every user listed (current) is next to the current user 
```
gator users
``` 

# Gator 🐊

## What is Gator?
Gator is a _multi-user blog aggregator_.
You can use it to follow website feeds and **always stay tuned, with multiple people!**

This application was created with the course on [Boot.dev](https://www.boot.dev/).

## How do I install Gator?
Installation instructions for Gator:

### Windows PowerShell (the default for Windows)

1. In the command line, install **PostgreSQL v15+, Go v1.27+, and Goose** if you haven't.
2. Run `go install github.com/ivanprogramming987/gator-bootdev`.
3. Run `echo {"db_url":"postgres://postgres:[password]@localhost:5432/gator?sslmode=disable"} > ~/.gatorconfig.json` where `[password]` is your Postgres password.
4. Run `Start-Service [name]` where `[name]` is the output from `Get-Service *postgres*`.
5. Run `psql -U postgres`. That should open a command line that looks like this: `postgres=#`.
6. In that command line, run `CREATE DATABASE gator;`, then `\c gator`. That should open a command line that looks like this: `gator=#`
7. In **that** command line, run `ALTER USER postgres PASSWORD [password]` where `[password]` is _the database user's (in step 1 we altered the system user's)_ password.
8. Run `exit` to leave the psql shell.
9. Run `goose -dir gator-bootdev/sql/schema up`.

### Bash (older Macs, WSL, some Linux computers)

1. In the command line, install **PostgreSQL v15+, Go v1.27+, and Goose** if you haven't.
2. Run `go install github.com/ivanprogramming987/gator-bootdev`.
3. Run `sudo passwd postgres` to change _the system user's_ Postgres password. _Be sure you won't forget it._
4. Run `sudo service postgresql start`.
5. Run `sudo -u postgres psql`. That should open a command line that looks like this: `postgres=#`.
6. In that command line, run `CREATE DATABASE gator;`, then `\c gator`. That should open a command line that looks like this: `gator=#`.
7. In **that** command line, run `ALTER USER postgres PASSWORD [password]` where `[password]` is _the database user's (in step 3 we altered the system user's)_ password.
8. Run `exit` to leave the psql shell.
9. Run `echo {"db_url":"postgres://postgres:[password]@localhost:5432/gator?sslmode=disable"} > ~/.gatorconfig.json` where `[password]` is your password.
10. Run `goose -dir gator-bootdev/sql/schema postgres 'postgres://postgres:[password]@localhost:5432/gator' up` where `[password]` is your password.

### Zsh (modern Macs, some Linux computers)

1. In the command line, install **PostgreSQL v15+, Go v1.27+, and Goose** if you haven't.
2. Run `go install github.com/ivanprogramming987/gator-bootdev`.
3. Run `brew services start postgresql@15`.
4. Run `psql postgres`. That should open a command line that looks like this: `postgres=#`.
5. In that command line, run `CREATE DATABASE gator;`, then `\c gator`. That should open a command line that looks like this: `gator=#`.
6. Run `exit` to leave the psql shell.
7. Run `echo {"db_url":"postgres://[username]:@localhost:5432/gator?sslmode=disable"} > ~/.gatorconfig.json` where `[username]` is your username.
8. Run `goose -dir gator-bootdev/sql/schema postgres 'postgres://[username]:@localhost:5432/gator' up` where `[username]` is your username.

## How do I use Gator?

### To use Gator

1. Type `cd gator-bootdev`.
2. Type `gator-bootdev [command] [args]` to run the command named by `[command]` with arguments `[args]`.

### Possible commands

- `register [username]` Registers a user with username `[username]` to Gator and logs that user in. _You can register as many users as you want._
- `login [username]` Logs in an _already registered user_ with username `[username]` to Gator.
- `users` Prints all the registered users, and shows which one is the current user.
- `addfeed [feedname] [url]` Creates a feed named the value of `[feedname]`, with URL `[url]`.
- `feeds` Prints all the feeds in the database, with their creators, URLs, and names.
- `follow [url]` Follows a feed with URL `[url]`.
- `following` Prints all the _names of the feeds_ you are following.
- `unfollow [url]` Unfollows a feed with URL `[url]`.
- `agg` Aggregates all the posts from your followed feeds in a never-ending loop, which can be terminated by pressing `Ctrl+C` or `Cmd+C`.
- `browse [limit]` Shows up to `[limit]` posts from your followed feeds. If not provided, `[limit]` defaults to 2. _The posts must be aggregated by running `agg`. You can leave `agg` running in the background while you use `browse` in another terminal._

#### DANGER ZONE

- `reset` Resets the database. **WARNING! ONCE YOU DO THIS, THERE IS NO GOING BACK!! BE ABSOLUTELY SURE BEFORE YOU RUN IT!**

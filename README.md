Running the program is only possible with Postgres and Go installed. Please check that you have them installed doing: 
```bash go version``` and ```bash psql --version```

If both commands print version information, you're ready to run the program.

Install the gator CLI using: ```bash go install github.com/mirkocuchan/gator@latest ```

After installation, make sure your Go bin directory is in your PATH so you can run: ```bash gator``` from anywhere in your terminal.

Before running the program, create a config file named `.gatorconfig.json` in your home directory.

Example configuration:

```json
{
  "db_url": "postgres://username:password@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
```

Replace `username`, `password`, and `gator` with your PostgreSQL credentials and database name. 

Available CLI commands:

```bash gator register <username> ``` - Create a new user.

```bash gator login <username> ``` - Log into an existing user.

```bash gator addfeed "<feed name>" "<feed url>" ``` - Add and follow an RSS feed.

```bash gator agg 30s ``` - Start the feed aggregator and scrape feeds every 30 seconds.

```bash gator browse ``` - Browse recent posts from feeds you follow.

You can also specify how many posts to show:

```bash
gator browse 10
```
Examples:

```bash
gator addfeed "Hacker News" "https://hnrss.org/newest"
```

Running the program is only possible with Postgres and Go installed. Please check that you have them installed doing: 
```bash go version``` and ```bash psql --version```

If both commands print version information, you're ready to run the program.

Install the gator CLI using: ```bash go install github.com/mirkocuchan/gator@latest ```

After installation, make sure your Go bin directory is in your PATH so you can run: ```bash gator``` from anywhere in your terminal.

Database Setup: First, create a PostgreSQL database using this command. This project uses Goose to manage database migrations.
```bash
createdb gator
```
Install Goose (if you haven't already):
```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
```
Run migrations: Navigate to the directory containing your migration files (usually sql/schema/) and execute:
```bash
goose postgres "postgres://username:password@localhost:5432/gator?sslmode=disable" up
```
Once the migrations are complete, your database will have all the necessary tables to start using the application.

The gator CLI expects a configuration file named .gatorconfig.json located in your home directory. This file tells the application how to connect to your database and tracks the currently logged-in user.

Create the file in your home folder:

- Linux/macOS: ~/.gatorconfig.json
- Windows: `%USERPROFILE%\.gatorconfig.json`

Add the following JSON structure:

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

package main
import _ "github.com/lib/pq"
import (
	"fmt"
	"github.com/mirkocuchan/gator/internal/config"
	"log"
	"errors"
	"os"
	"time"
	"database/sql"
	"context"
	"github.com/google/uuid"
	"github.com/mirkocuchan/gator/internal/database"
)
type state struct {
    cfg *config.Config
	db  *database.Queries
}

type command struct {
    name string
    arguments []string
}

type commands struct {
	commands_y_funciones map[string]func(*state, command) error
}

func handlerLogin(s *state, cmd command) error{
	if len(cmd.arguments) == 0 {
		return errors.New("username is required")
	}
	ctx := context.Background()

	name := cmd.arguments[0]
	_, err := s.db.GetUser(ctx, name)
	if err != nil{
		return errors.New("user doesn't exist in the database")
	}

	err = s.cfg.SetUser(name)
	if err != nil{
		return err
	}
	fmt.Println("user has been set")
	return nil
}

func handlerRegister(s *state, cmd command) error{
	if len(cmd.arguments) == 0 {
		return errors.New("username is required")
	}
	ctx := context.Background()
	newUUID := uuid.New()
	created_at := time.Now()
	updated_at := time.Now()
	name := cmd.arguments[0]

	u := database.CreateUserParams{
		ID: newUUID,
		CreatedAt: created_at,
		UpdatedAt: updated_at,
		Name: name,
	}
	_, err := s.db.GetUser(ctx, name)
	if err == nil{
		return errors.New("user already exists")
	}
	newUser, err := s.db.CreateUser(ctx, u)
	if err != nil{
		return err
	}
	err = s.cfg.SetUser(name)
	if err != nil{
		return err
	}

	fmt.Println("user was created")
	fmt.Println(newUser)
	return nil
}

func handlerReset(s *state, cmd command) error{
	ctx := context.Background()
	err := s.db.DeleteUsers(ctx)
	if err != nil{
		return errors.New("deletion not successful")
	}
	fmt.Println("deletion successful")
	return nil
}

func handlerUsers(s *state, cmd command) error{
	ctx := context.Background()
	
	users, err := s.db.GetUsers(ctx)
	if err != nil{
		return err
	}

	for _, user := range users{
		if user.Name == s.cfg.CurrentUserName{
			fmt.Printf("* %s (current)\n", user.Name)
		}else{
			fmt.Printf("* %s\n", user.Name)
		}
	}
	return nil
}

func (c *commands) run(s *state, cmd command) error{
	res, ok := c.commands_y_funciones[cmd.name]
	if ok{
		err := res(s, cmd)
		if err != nil {
    		return err
		}
	}else{
		return errors.New("no existe ese command")
	}
	return nil
} 

func (c *commands) register(name string, f func(*state, command) error){
	c.commands_y_funciones[name] = f 
}

func main(){
	config, err := config.Read()
    if err != nil {
        log.Fatal(err)
    }
	dbURL := config.DBURL

	db, err := sql.Open("postgres", dbURL)
	dbQueries := database.New(db)

	CLIcommand := os.Args
	if len(os.Args) < 2{
		log.Fatal("not enough arguments were provided")
	}
	c := command{
    	name: CLIcommand[1],
    	arguments: CLIcommand[2:],
	}
	s := state{
    	cfg: &config,
		db: dbQueries,
	}
	cmds := commands{
		commands_y_funciones : map[string]func(*state, command) error{"login": handlerLogin, "register": handlerRegister, 
		"reset": handlerReset, "users": handlerUsers, "agg": handlerAgg, "addfeed": middlewareLoggedIn(handlerAddFeed), "feeds": handlerFeeds, 
		"follow": middlewareLoggedIn(handlerFollow), "following": middlewareLoggedIn(handlerFollowing), "unfollow": middlewareLoggedIn(handlerUnfollow),
		"browse": middlewareLoggedIn(handlerBrowse),},
	}
	res := cmds.run(&s, c)
	if res != nil{
		log.Fatal(res)
	}
}

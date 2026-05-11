package main
import _ "github.com/lib/pq"
import (
	"fmt"
	"github.com/mirkocuchan/gator/internal/config"
	"log"
	"errors"
	"os"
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

	err := s.cfg.SetUser(cmd.arguments[0])
	if err != nil{
		return err
	}
	fmt.Println("user has been set")
	return nil
}

func handlerRegister(s *state, cmd commmand) error{
	if len(cmd.arguments) == 0 {
		return errors.New("username is required")
	}
	newUser, err := createUser(ctx, arg)
	if err != nil{
		return err
	}
	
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
	}
	cmds := commands{
		commands_y_funciones : map[string]func(*state, command) error{"login": handlerLogin, "register": handlerRegister},
	}
	res := cmds.run(&s, c)
	if res != nil{
		log.Fatal(res)
	}
}

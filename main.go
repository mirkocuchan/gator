package main

import (
	"fmt"
	"github.com/mirkocuchan/gator/internal/config"
	"log"
	"errors"
)
type state struct {
    cfg *Config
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
		return errors.New("command is empty")
	}

	err = s.cfg.SetUser(cmd.arguments[0])
	if err != nil{
		return err
	}
	fmt.Println("user has been set")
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
	cfg, err := config.Read()
    if err != nil {
        log.Fatal(err)
    }

	state{
    	cfg: *Config
	}

	res, err = config.Read()
	fmt.Println(res)
}

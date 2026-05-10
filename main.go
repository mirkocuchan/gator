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

func main(){
	res, err := config.Read()
    if err != nil {
        log.Fatal(err)
    }

	err = res.SetUser("mirko")
	if err != nil{
		log.Fatal(err)
	}

	res, err = config.Read()
	fmt.Println(res)
	
}

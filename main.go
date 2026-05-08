package main

import (
	"fmt"
	"github.com/mirkocuchan/gator/internal/config"
	"log"
)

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

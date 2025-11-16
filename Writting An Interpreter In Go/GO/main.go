package main

import (
	"fmt"
	"os"
	"os/user"
	"strings"

	"com.github.DanielACashion.WIG/repl"
)

func main() {
	user, err := user.Current()
	if err != nil {
		os.Exit(1)
	}
	var username string
	if len(strings.Split(user.Username, "\\")) > 1 {
		username = strings.Split(user.Username, "\\")[1]
	}
	fmt.Printf("Hello %s! This is the Monkey programming language!\n", username)
	fmt.Printf("Feel free to type in commands")
	repl.Start(os.Stdin, os.Stdout)
}

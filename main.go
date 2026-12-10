package main

import (
	"fmt"
	"os"

	"github.com/colineckert/gator-cli/internal/config"
)

type state struct {
	config *config.Config
}

func main() {
	c, err := config.Read()
	if err != nil {
		fmt.Printf("Error reading config: %v\n", err)
	}

	s := &state{
		config: c,
	}

	cmds := &commands{
		commandNames: make(map[string]func(*state, command) error),
	}

	cmds.register("login", handlerLogin)

	args := os.Args
	if len(args) < 2 {
		fmt.Println("No command provided")
		os.Exit(1)
	}

	cmd := command{
		name: args[1],
		args: args[2:],
	}

	if err := cmds.run(s, cmd); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}

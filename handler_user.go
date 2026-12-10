package main

import (
	"fmt"
	"os"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		fmt.Println("login command requires username")
		os.Exit(1)
	}

	s.config.SetUser(cmd.args[0])
	fmt.Printf("Logged in as %s\n", s.config.CurrentUserName)

	return nil
}

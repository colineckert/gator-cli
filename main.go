package main

import (
	"fmt"

	"github.com/colineckert/gator-cli/internal/config"
)

func main() {
	c, err := config.Read()
	if err != nil {
		fmt.Printf("Error reading config: %v\n", err)
	}
	c.SetUser("Colin Eckert")

	c, err = config.Read()
	if err != nil {
		fmt.Printf("Error reading config: %v\n", err)
	}
	fmt.Printf("DB URL: %s\n", c.DbURL)
	fmt.Printf("Current user: %s\n", c.CurrentUserName)
}

package main

import (
	"os"
)

func commandExit(config *config, arguments []string) error {
	println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

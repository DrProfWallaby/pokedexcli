package main

import (
	"os"
)

func commandExit(config *config) error {
	println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

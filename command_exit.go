package main

import(
	"os"
)

func commandExit() error {
	println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}
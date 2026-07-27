package main

import (
	"fmt"
)

func commandHelp(config *config, arguments []string) error {
	commandNames := []string{"help", "exit", "map", "mapb", "explore", "catch", "inspect"}
	fmt.Printf("Welcome to the Pokedex!\nUsage:\n\n")
	for _, command := range commandNames {
		fmt.Printf("%s: %s\n", commands[command].name, commands[command].description)
	}
	return nil
}

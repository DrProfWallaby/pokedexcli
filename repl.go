package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

type config struct {
	next     *string
	previous *string
}

var commands = make(map[string]cliCommand)
var REPLConfig = &config{}

func populateCommands() {
	commands["exit"] = cliCommand{
		name:        "exit",
		description: "Exit the Pokedex",
		callback:    commandExit,
	}
	commands["help"] = cliCommand{
		name:        "help",
		description: "Displays a help message",
		callback:    commandHelp,
	}
	commands["map"] = cliCommand{
		name:        "map",
		description: "Displays the next 20 locations",
		callback:    commandMap,
	}
	commands["mapb"] = cliCommand{
		name:        "mapb",
		description: "Displays the previous 20 locations",
		callback:    commandMapb,
	}
}

func cleanInput(text string) []string {
	words := strings.Fields(strings.ToLower(strings.Trim(text, " ")))
	return words
}

func REPLLoop() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		words := cleanInput(input)
		if len(words) == 0 {
			println("Try 'help' if you're stuck")
			continue
		}
		command, ok := commands[words[0]]
		if ok {
			err := command.callback(REPLConfig)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		} else {
			println("Unknown command")
		}
	}
}

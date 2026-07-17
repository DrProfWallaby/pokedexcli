package main

import(
	"fmt"
	"bufio"
	"strings"
	"os"
)

type cliCommand struct {
	name 		string
	description string
	callback 	func() error
}

var commands = make(map[string]cliCommand)

func populateCommands() {
	commands["exit"] = cliCommand{
		name: 		 "exit",
		description: "Exit the Pokedex",
		callback: 	 commandExit,
	}
	commands["help"] = cliCommand{
		name: 		 "help",
		description: "Displays a help message",
		callback: 	 commandHelp,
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
		command, ok := commands[words[0]]
		if ok {
			err := command.callback()
			if err != nil {
				fmt.Printf("Error: %v", err)
			}
		}else{
			println("Unknown command")
		}
	}
}
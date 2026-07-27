package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
	"github.com/drprofwallaby/pokedexcli/internal/pokecache"
	"github.com/drprofwallaby/pokedexcli/internal/pokeapi"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, []string) error
}

type config struct {
	next     *string
	previous *string
	cache 	 *pokecache.Cache
	pokedex  map[string]pokeapi.Pokemon
}

var commands = make(map[string]cliCommand)
var REPLConfig = &config{
	cache: pokecache.NewCache(5 * time.Second),
	pokedex: make(map[string]pokeapi.Pokemon),
}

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
	commands["explore"] = cliCommand{
		name: "explore",
		description: "Displays the available Pokemon at a given location",
		callback: commandExplore,
	}
	commands["catch"] = cliCommand{
		name: "catch",
		description: "Attempt to catch a Pokemon",
		callback: commandCatch,
	}
	commands["inspect"] = cliCommand{
		name: "inspect",
		description: "Inspect a previously caught Pokemon",
		callback: commandInspect,
	}
	commands["pokedex"] = cliCommand{
		name: "pokedex",
		description: "Displays a list of caught Pokemon",
		callback: commandPokedex,
	}
}

func cleanInput(text string) []string {
	words := strings.Fields(strings.ToLower(strings.Trim(text, " ")))
	return words
}

func REPLLoop() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		arguments := []string{}
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		words := cleanInput(input)
		if len(words) == 0 {
			println("Try 'help' if you're stuck")
			continue
		}
		if len(words) > 1 {
			for i := 1; i < len(words); i++ {
				arguments = append(arguments, words[i])
			}
		}
		command, ok := commands[words[0]]
		if ok {
			err := command.callback(REPLConfig, arguments)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		} else {
			println("Unknown command")
		}
	}
}

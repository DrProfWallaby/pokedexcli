package main
import (
	"errors"
	"fmt"
)

func commandInspect(config *config, arguments []string) error {
	if len(arguments) <= 0 {
		return errors.New("What are you trying to inspect?")
	}
	pokemon, ok := config.pokedex[arguments[0]]
	if !ok {
		return errors.New("You haven't caught that pokemon")
	}
	fmt.Printf("Name: %v\n", pokemon.Name)
	fmt.Printf("Height: %v\n", pokemon.Height)
	fmt.Printf("Weight: %v\n", pokemon.Weight)
	println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("  -%v: %v\n", stat.Stat.Name, stat.BaseStat)
	}
	println("Types:")
	for _, typing := range pokemon.Types {
		fmt.Printf("  - %v\n", typing.Type.Name)
	}
	return nil
}
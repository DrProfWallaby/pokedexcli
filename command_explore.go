package main

import (
	"errors"
	"github.com/drprofwallaby/pokedexcli/internal/pokeapi"
)

func commandExplore(config *config, arguments []string) error {
	if len(arguments) <= 0 {
		return errors.New("Please specify where you would like to explore.")
	}
	url := "https://pokeapi.co/api/v2/location-area/" + arguments[0]
	body, err := pokeapi.GetJSON(url, config.cache)
	if err != nil {
		return err
	}
	detailedPage, err := pokeapi.UnmarshalDetailedPage(body)
	if err != nil {
		return err
	}
	println("Found Pokemon:")
	for _, encounter := range detailedPage.PokemonEncounters {
		name := encounter.Pokemon.Name
		println("- " + name)
	}
	return nil	
}
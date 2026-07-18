package main

import (
	"errors"
	"github.com/drprofwallaby/pokedexcli/internal/pokeapi"
)

func commandMapb(config *config) error {
	url := ""
	if config.previous == nil {
		return errors.New("you're on the first page\n")
	} else if config.previous != nil {
		url = *config.previous
	}

	body, err := pokeapi.GetLocationArea(url)
	if err != nil {
		return err
	}
	page, err := pokeapi.Unmarshal(body)
	if err != nil {
		return err
	}
	config.next = page.Next
	config.previous = page.Previous
	for _, area := range page.Results {
		println(area.Name)
	}
	return nil
}

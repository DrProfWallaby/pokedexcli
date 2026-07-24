package main

import (
	"errors"
	"github.com/drprofwallaby/pokedexcli/internal/pokeapi"
)

func commandMapb(config *config, arguments []string) error {
	url := ""
	if config.previous == nil {
		return errors.New("you're on the first page\n")
	} else if config.previous != nil {
		url = *config.previous
	}

	body, err := pokeapi.GetJSON(url, config.cache)
	if err != nil {
		return err
	}
	page, err := pokeapi.UnmarshalPage(body)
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

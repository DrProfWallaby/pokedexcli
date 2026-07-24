package main

import (
	"errors"
	"github.com/drprofwallaby/pokedexcli/internal/pokeapi"
)

func commandMap(config *config, arguments []string) error {
	url := ""
	if config.next == nil && config.previous == nil {
		url = "https://pokeapi.co/api/v2/location-area/"
	} else if config.next != nil {
		url = *config.next
	} else if config.next == nil {
		return errors.New("you're on the last page\n")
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

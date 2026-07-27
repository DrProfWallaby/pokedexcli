package main

import (
	"errors"
	"math/rand"
	"github.com/drprofwallaby/pokedexcli/internal/pokeapi"
)

func commandCatch(config *config, arguments []string) error {
	name := arguments[0]
	if len(arguments) <= 0 {
		return errors.New("What are you trying to catch?")
	}
	url := "https://pokeapi.co/api/v2/pokemon/" + name
	body, err := pokeapi.GetJSON(url, config.cache)
	if err != nil {
		return err
	}
	pokemon, err := pokeapi.UnmarshalPokemon(body)
	if err != nil {
		return err
	}
	println("Throwing a Pokeball at " + name + "...")
	exp := pokemon.BaseExperience
	attempt := rand.Intn(700)
	if attempt >= exp {
		println(name + " was caught!")
		println("You may now inspect it with the inspect command.")
		config.pokedex[name] = pokemon
	}else{
		println(name + " escaped!")
	}
	return nil
}
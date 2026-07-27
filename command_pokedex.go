package main

func commandPokedex(config *config, arguments []string) error {
	for _, pokemon := range config.pokedex {
		println("  - " + pokemon.Name)
	}
	return nil
}
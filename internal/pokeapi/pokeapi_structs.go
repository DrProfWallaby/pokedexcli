package pokeapi

type LocationArea struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	}

type Pokemon struct {
	BaseExperience int `json:"base_experience"`
	ID             int `json:"id"`
	Weight 		   int `json:"weight"`
}

type Page struct {
	Count    int            `json:"count"`
	Next     *string        `json:"next"`
	Previous *string        `json:"previous"`
	Results  []LocationArea `json:"results"`
}

type DetailedPage struct {
	PokemonEncounters PokemonEncounters `json:"pokemon_encounters"`
}
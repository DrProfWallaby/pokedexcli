package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"github.com/drprofwallaby/pokedexcli/internal/pokecache"
)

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


type Page struct {
	Count    int            `json:"count"`
	Next     *string        `json:"next"`
	Previous *string        `json:"previous"`
	Results  []LocationArea `json:"results"`
}

type DetailedPage struct {
	PokemonEncounters PokemonEncounters `json:"pokemon_encounters"`
}

func GetJSON(url string, cache *pokecache.Cache) ([]byte, error) {
	entry, ok := cache.Get(url)
	if ok {
		return entry, nil
	}
	res, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode > 299 {
		err = fmt.Errorf("Response failed with status code: %d", res.StatusCode)
		return nil, err
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	cache.Add(url, body)
	return body, nil
}

func UnmarshalPage(body []byte) (Page, error) {
	page := Page{}
	err := json.Unmarshal(body, &page)
	if err != nil {
		return Page{}, err
	}
	return page, nil
}

func UnmarshalDetailedPage(body []byte) (DetailedPage, error) {
	detailedPage := DetailedPage{}
	err := json.Unmarshal(body, &detailedPage)
	if err != nil {
		return DetailedPage{}, err
	}
	return detailedPage, nil
}

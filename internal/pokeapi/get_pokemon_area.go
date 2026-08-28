package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type EncounterPokemons struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

func (c *Client) ListPokemonsArea(area string) (EncounterPokemons, error) {
	url := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s", area)
	if val, ok := c.cache.Get(url); ok {
		var pokemonList EncounterPokemons
		err := json.Unmarshal(val, &pokemonList)
		if err != nil {
			return EncounterPokemons{}, err
		}
		return pokemonList, nil
	}

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return EncounterPokemons{}, fmt.Errorf("fail to create new request %w", err)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return EncounterPokemons{}, fmt.Errorf("There is problem: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode > 299 {
		return EncounterPokemons{}, fmt.Errorf("Bad status error : %w", err)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return EncounterPokemons{}, fmt.Errorf("failed to read response: %w", err)
	}
	c.cache.Add(url, data)
	var pokemonList EncounterPokemons
	if err := json.Unmarshal(data, &pokemonList); err != nil {
		fmt.Println(url)
		return EncounterPokemons{}, fmt.Errorf("failed to decode json: %w", err)
	}
	return pokemonList, nil
}

package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Pokemon struct {
	Height  int    `json:"height"`
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Order   int    `json:"order"`
	Species struct {
		Name string `json:"name"`
	} `json:"species"`
	Stats []struct {
		BaseStat int `json:"base_stat"`
		Effort   int `json:"effort"`
		Stat     struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"type"`
	} `json:"types"`
	Weight int `json:"weight"`
}

func (c *Client) GetPokemonArea(pokemonName string) (Pokemon, error) {
	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s", pokemonName)
	if val, ok := c.cache.Get(url); ok {
		var pokeInfo Pokemon
		err := json.Unmarshal(val, &pokeInfo)
		if err != nil {
			return Pokemon{}, err
		}
		return pokeInfo, nil
	}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return Pokemon{}, fmt.Errorf("fail to create new request %w", err)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Pokemon{}, fmt.Errorf("There is problem: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode > 299 {
		return Pokemon{}, fmt.Errorf("Bad status error : %w", err)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return Pokemon{}, fmt.Errorf("failed to read response: %w", err)
	}
	c.cache.Add(url, data)
	var pokeInfo Pokemon
	if err := json.Unmarshal(data, &pokeInfo); err != nil {
		fmt.Println(url)
		return Pokemon{}, fmt.Errorf("failed to decode json: %w", err)
	}
	return pokeInfo, nil
}

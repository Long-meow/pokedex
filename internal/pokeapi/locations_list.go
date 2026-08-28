package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type RespLocationList struct {
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
	} `json:"results"`
}

func (c *Client) ListLocations(parseUrl *string) (RespLocationList, error) {
	url := "https://pokeapi.co/api/v2/location-area"
	if parseUrl != nil {
		url = *parseUrl
	}

	if val, ok := c.cache.Get(url); ok {
		var respLocations RespLocationList
		err := json.Unmarshal(val, &respLocations)
		if err != nil {
			return RespLocationList{}, err
		}
		return respLocations, nil
	}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return RespLocationList{}, fmt.Errorf("fail to create new request %w", err)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return RespLocationList{}, fmt.Errorf("network error: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode > 299 {
		return RespLocationList{}, fmt.Errorf("Bad status error : %w", err)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return RespLocationList{}, fmt.Errorf("failed to read response: %w", err)
	}
	c.cache.Add(url, data)
	var respLocations RespLocationList
	if err := json.Unmarshal(data, &respLocations); err != nil {
		fmt.Println(url)
		return RespLocationList{}, fmt.Errorf("failed to decode json: %w", err)
	}

	return respLocations, nil
}

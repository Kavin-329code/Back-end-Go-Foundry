package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Location holds the detailed JSON response from /location-area/{name},
// specifically the PokemonEncounters slice listing every Pokemon in that area.
type Location struct {
	Name              string `json:"name"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

// GetLocation fetches details (including encounterable Pokemon) for a single location area.
// It checks the cache first so exploring the same area twice skips the network request.
func (c *Client) GetLocation(locationName string) (Location, error) {
	url := baseURL + "/location-area/" + locationName

	// 1. Check the cache first
	if val, ok := c.cache.Get(url); ok {
		locationResp := Location{}
		err := json.Unmarshal(val, &locationResp)
		if err != nil {
			return Location{}, err
		}
		return locationResp, nil
	}

	// 2. Cache miss: fetch from PokeAPI
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Location{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Location{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode > 299 {
		return Location{}, fmt.Errorf("bad status code: %d", resp.StatusCode)
	}

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return Location{}, err
	}

	locationResp := Location{}
	err = json.Unmarshal(dat, &locationResp)
	if err != nil {
		return Location{}, err
	}

	// 3. Save raw response bytes in cache for future explore calls
	c.cache.Add(url, dat)

	return locationResp, nil
}

package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type LocationAreasResp struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func (c *Client) ListLocationAreas(pageURL *string) (LocationAreasResp, error) {
	url := baseURL + "/location-area"
	if pageURL != nil {
		url = *pageURL
	}

	// 1. Check the cache first using the full request URL as the key.
	if val, ok := c.cache.Get(url); ok {
		// Cache hit: decode the saved bytes directly and skip the network request.
		locationResp := LocationAreasResp{}
		err := json.Unmarshal(val, &locationResp)
		if err != nil {
			return LocationAreasResp{}, err
		}
		return locationResp, nil
	}

	// 2. Cache miss: fetch from PokeAPI over HTTP.
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationAreasResp{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return LocationAreasResp{}, err
	}
	defer resp.Body.Close()

	// Do not cache failed HTTP status codes.
	if resp.StatusCode > 299 {
		return LocationAreasResp{}, fmt.Errorf("bad status code: %d", resp.StatusCode)
	}

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return LocationAreasResp{}, err
	}

	// Decode the JSON first so we never cache invalid/corrupted JSON responses.
	locationResp := LocationAreasResp{}
	err = json.Unmarshal(dat, &locationResp)
	if err != nil {
		return LocationAreasResp{}, err
	}

	// 3. Both the HTTP status and JSON decoding succeeded—save raw bytes in cache.
	c.cache.Add(url, dat)

	return locationResp, nil
}

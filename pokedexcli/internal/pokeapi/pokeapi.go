package pokeapi

import (
	"net/http"
	"time"

	"github.com/Kavin-329code/pokedexcli/internal/pokecache"
)

const baseURL = "https://pokeapi.co/api/v2"

// Client now holds both an http.Client for network calls and a pokecache.Cache
// so every request method on Client shares the same in-memory cache.
type Client struct {
	cache      pokecache.Cache
	httpClient http.Client
}

// NewClient initializes the HTTP client and creates the cache once with the given
// reaping interval (e.g., 5 minutes).
func NewClient(timeout, cacheInterval time.Duration) Client {
	return Client{
		cache: pokecache.NewCache(cacheInterval),
		httpClient: http.Client{
			Timeout: timeout,
		},
	}
}

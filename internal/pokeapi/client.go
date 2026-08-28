package pokeapi

import (
	"net/http"
	"time"

	"github.com/Long-meow/pokedex/internal/pokecache"
)

type Client struct {
	httpClient http.Client
	cache      *pokecache.Cache
}

func NewClient(timeout, intervalCache time.Duration) Client {
	newCache := pokecache.NewCache(intervalCache)
	return Client{
		httpClient: http.Client{
			Timeout: timeout,
		},
		cache: newCache,
	}
}

package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"pokedexcli/internal/pokecache"
	"time"
)

type Client struct {
	cache *pokecache.Cache
}

func NewClient(interval time.Duration) *Client {
	return &Client{cache: pokecache.NewCache(interval)}
}

type PokeLocations struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type PokenemonsAtLocation struct {
	EncounterMethodRates []struct {
		EncounterMethod struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"encounter_method"`
		VersionDetails []struct {
			Rate    int `json:"rate"`
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"encounter_method_rates"`
	GameIndex int `json:"game_index"`
	ID        int `json:"id"`
	Location  struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"location"`
	Name  string `json:"name"`
	Names []struct {
		Language struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
		Name string `json:"name"`
	} `json:"names"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
		VersionDetails []struct {
			EncounterDetails []struct {
				Chance          int   `json:"chance"`
				ConditionValues []any `json:"condition_values"`
				MaxLevel        int   `json:"max_level"`
				Method          struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				} `json:"method"`
				MinLevel int `json:"min_level"`
			} `json:"encounter_details"`
			MaxChance int `json:"max_chance"`
			Version   struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"pokemon_encounters"`
}

type Pokemon struct {
	BaseExperience int `json:"base_experience"`

	Height int `json:"height"`

	Name string `json:"name"`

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

func (c *Client) GetPokemonLocations(url string) (PokeLocations, error) {

	if val, ok := c.cache.Get(url); ok {
		data := PokeLocations{}
		err := json.Unmarshal(val, &data)

		if err != nil {
			return PokeLocations{}, err
		}

		return data, nil
	}

	res, err := http.Get(url)
	if err != nil {

		return PokeLocations{}, err
	}
	body, err := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode > 299 {
		return PokeLocations{}, fmt.Errorf("bad status code: %d, body: %s", res.StatusCode, body)
	}
	if err != nil {
		return PokeLocations{}, err
	}

	data := PokeLocations{}
	err = json.Unmarshal(body, &data)
	if err != nil {
		return PokeLocations{}, err
	}

	c.cache.Add(url, body)

	return data, nil
}

func (c *Client) GetPokemons(url string) (PokenemonsAtLocation, error) {
	if val, ok := c.cache.Get(url); ok {
		data := PokenemonsAtLocation{}
		err := json.Unmarshal(val, &data)

		if err != nil {
			return data, err
		}

		return data, nil
	}

	res, err := http.Get(url)
	if err != nil {

		return PokenemonsAtLocation{}, err
	}
	body, err := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode > 299 {
		return PokenemonsAtLocation{}, fmt.Errorf("bad status code: %d, body: %s", res.StatusCode, body)
	}
	if err != nil {
		return PokenemonsAtLocation{}, err
	}

	data := PokenemonsAtLocation{}
	err = json.Unmarshal(body, &data)
	if err != nil {
		return PokenemonsAtLocation{}, err
	}

	c.cache.Add(url, body)

	return data, nil
}

func (c *Client) GetPokemonInfo(url string) (Pokemon, error) {
	if val, ok := c.cache.Get(url); ok {
		data := Pokemon{}
		err := json.Unmarshal(val, &data)

		if err != nil {
			return data, err
		}

		return data, nil
	}

	res, err := http.Get(url)
	if err != nil {

		return Pokemon{}, err
	}
	body, err := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode > 299 {
		return Pokemon{}, fmt.Errorf("bad status code: %d, body: %s", res.StatusCode, body)
	}
	if err != nil {
		return Pokemon{}, err
	}

	data := Pokemon{}
	err = json.Unmarshal(body, &data)
	if err != nil {
		return Pokemon{}, err
	}

	c.cache.Add(url, body)

	return data, nil
}

package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) GetPokemon(name string) (Pokemon, error) {
	url := baseURL + "/pokemon/" + name

	data, ok := c.cache.Get(url)
	if ok {
		PokemonResp := Pokemon{}
		err := json.Unmarshal(data, &PokemonResp)
		if err != nil {
			return Pokemon{}, err
		}
		return PokemonResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Pokemon{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Pokemon{}, err
	}
	defer resp.Body.Close()

	data, err = io.ReadAll(resp.Body)
	if err != nil {
		return Pokemon{}, err
	}

	PokemonResp := Pokemon{}
	err = json.Unmarshal(data, &PokemonResp)
	if err != nil {
		return Pokemon{}, err
	}

	return PokemonResp, nil

}

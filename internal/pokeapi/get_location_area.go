package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) GetLocationArea(id string) (RespLocationArea, error) {
	url := baseURL + "/location-area/" + id

	data, ok := c.cache.Get(url)
	if ok {
		locationsResp := RespLocationArea{}
		err := json.Unmarshal(data, &locationsResp)
		if err != nil {
			return RespLocationArea{}, err
		}
		return locationsResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return RespLocationArea{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return RespLocationArea{}, err
	}
	defer resp.Body.Close()

	data, err = io.ReadAll(resp.Body)
	if err != nil {
		return RespLocationArea{}, err
	}

	c.cache.Add(url, data)

	locationsResp := RespLocationArea{}
	err = json.Unmarshal(data, &locationsResp)
	if err != nil {
		return RespLocationArea{}, err
	}

	return locationsResp, nil

}

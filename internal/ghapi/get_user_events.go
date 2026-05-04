package ghapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) GetUserEvents(username string) ([]Event, error) {
	url := baseURL + "/" + username + "/events"

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	events := []Event{}
	err = json.Unmarshal(data, &events)
	if err != nil {
		return nil, err
	}

	return events, nil
}

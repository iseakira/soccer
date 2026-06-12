package statsbomb

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const baseURL = "https://raw.githubusercontent.com/statsbomb/open-data/master/data"

type Client struct {
	http *http.Client
}

func NewClient() *Client {
	return &Client{http: &http.Client{}}
}

func (c *Client) fetch(path string, out any) error {
	url := baseURL + path
	resp, err := c.http.Get(url)
	if err != nil {
		return fmt.Errorf("fetch %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("fetch %s: status %d", url, resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read %s: %w", url, err)
	}

	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("decode %s: %w", url, err)
	}
	return nil
}

func (c *Client) Matches(compID, seasonID int) ([]MatchRaw, error) {
	var matches []MatchRaw
	err := c.fetch(fmt.Sprintf("/matches/%d/%d.json", compID, seasonID), &matches)
	return matches, err
}

func (c *Client) Events(matchID int) ([]Event, error) {
	var events []Event
	err := c.fetch(fmt.Sprintf("/events/%d.json", matchID), &events)
	return events, err
}

func (c *Client) Lineups(matchID int) ([]LineupTeam, error) {
	var lineups []LineupTeam
	err := c.fetch(fmt.Sprintf("/lineups/%d.json", matchID), &lineups)
	return lineups, err
}

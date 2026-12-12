package client

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/alexruf/tankerkoenig-go"
)

// GetPrices retrieves the current prices for the given station IDs.
//
// It replaces tankerkoenig-go's Prices.Get, which sends the IDs as a JSON array
// and ignores the "ok" field of the response. The API expects a comma-separated
// list, and a response with "ok": false is returned as an error.
func GetPrices(c *Client, ids ...string) (map[string]tankerkoenig.Price, error) {
	query := url.Values{}
	query.Add("ids", strings.Join(ids, ","))
	query.Add("apikey", c.APIKey)

	req, err := c.NewRequest("GET", "json/prices.php", query, nil)
	if err != nil {
		return nil, err
	}

	var root struct {
		Ok      bool                          `json:"ok"`
		Message string                        `json:"message"`
		Prices  map[string]tankerkoenig.Price `json:"prices"`
	}
	if _, err := c.Do(req, &root); err != nil {
		return nil, err
	}

	if !root.Ok {
		if root.Message == "" {
			return nil, errors.New("api returned ok=false")
		}
		return nil, fmt.Errorf("api returned ok=false: %s", root.Message)
	}

	return root.Prices, nil
}


package lastfm

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const (
	apiURL = "http://ws.audioscrobbler.com/2.0/"
)

type Client struct {
	apiKey string
	http   *http.Client
}

func NewClient(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
		http:   &http.Client{},
	}
}

type TopAlbumsResponse struct {
	TopAlbums struct {
		Albums []Album `json:"album"`
	} `json:"topalbums"`
}

type Album struct {
	Artist    Artist    `json:"artist"`
	Image     []Image   `json:"image"`
	Name      string    `json:"name"`
}

type Artist struct {
	Name string `json:"name"`
}

type Image struct {
	Size string `json:"size"`
	URL  string `json:"#text"`
}

func (c *Client) GetTopAlbums(user string, limit int) ([]Album, error) {
	url := fmt.Sprintf("%s?method=user.gettopalbums&user=%s&api_key=%s&format=json&limit=%d", apiURL, user, c.apiKey, limit)
	resp, err := c.http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var topAlbumsResponse TopAlbumsResponse
	if err := json.NewDecoder(resp.Body).Decode(&topAlbumsResponse); err != nil {
		return nil, err
	}

	return topAlbumsResponse.TopAlbums.Albums, nil
}

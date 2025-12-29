package gotidal

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type Playlist struct {
	Included []*Track
}

type PlaylistParams struct {
	Include string
}

func (c *Client) GetPlaylist(ctx context.Context, id string) (*Playlist, error) {
	if id == "" {
		return nil, ErrMissingRequiredParameters
	}

	response, err := c.request(ctx, http.MethodGet, concat("/playlists/", id), PlaylistParams{Include: "coverArt"})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to the playlists endpoint: %w", err)
	}

	var result *Playlist

	err = json.Unmarshal(response, &result)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal the playlists response body: %w", err)
	}

	return result, nil
}

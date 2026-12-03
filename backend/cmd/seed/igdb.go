package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

var IGDB_BaseURL = "https://api.igdb.com/v4/"

type authToken struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	TokenType   string `json:"token_type"`
}

type IGDBClient struct {
	http     *http.Client
	clientID string
	token    string
}

func (c *IGDBClient) getAuth(clientID, clientSecret string) error {
	authString := "https://id.twitch.tv/oauth2/token?client_id=" + clientID +
		"&client_secret=" + clientSecret +
		"&grant_type=client_credentials"
	res, err := http.Post(authString, "", nil)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	if res.StatusCode != 200 {
		return fmt.Errorf("auth request failed: status code %v, status: %v", res.StatusCode, res.Status)
	}

	var token authToken
	if err := json.Unmarshal(body, &token); err != nil {
		return err
	}
	c.clientID = clientID
	c.token = token.AccessToken

	return nil
}

func (c *IGDBClient) SendRequest(endpoint, body string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodPost, IGDB_BaseURL+endpoint, strings.NewReader(body))
	if err != nil {
		return []byte{}, err
	}

	req.Header.Set("Client-ID", c.clientID)
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return []byte{}, err
	}
	defer res.Body.Close()
	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		return []byte{}, err
	}
	if !(res.StatusCode >= 200 && res.StatusCode < 300) {
		return []byte{}, errors.New(string(resBody))
	}
	return resBody, nil

}

func (c *IGDBClient) FetchAll(endpoint string, bodies []string) ([]json.RawMessage, error) {
	var out []json.RawMessage
	for i, body := range bodies {
		if i > 0 {
			time.Sleep(250 * time.Millisecond)
		}
		raw, err := c.SendRequest(endpoint, body)
		if err != nil {
			return nil, err
		}
		var page []json.RawMessage
		if err := json.Unmarshal(raw, &page); err != nil {
			return nil, fmt.Errorf("%s: %w", endpoint, err)
		}
		out = append(out, page...)
	}
	return out, nil
}

func pagedBodies(query string, total int) []string {
	var bodies []string
	for off := 0; off < total; off += 500 {
		bodies = append(bodies, fmt.Sprintf("%s limit %d; offset %d;", query, min(500, total-off), off))
	}
	return bodies
}

func idBodies(fields string, ids []int64) []string {
	var bodies []string
	for start := 0; start < len(ids); start += 500 {
		batch := ids[start:min(start+500, len(ids))]
		strs := make([]string, len(batch))
		for i, id := range batch {
			strs[i] = strconv.FormatInt(id, 10)
		}
		bodies = append(bodies, fmt.Sprintf("fields %s; where id = (%s); limit %d;",
			fields, strings.Join(strs, ","), len(batch)))
	}
	return bodies
}

func decode[T any](raw []json.RawMessage) ([]T, error) {
	out := make([]T, len(raw))
	for i, r := range raw {
		if err := json.Unmarshal(r, &out[i]); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func cached(key string, load func() ([]json.RawMessage, error)) ([]json.RawMessage, error) {
	path := fmt.Sprintf("./cache/requests/%x.json", sha256.Sum256([]byte(key)))
	if data, err := os.ReadFile(path); err == nil {
		var out []json.RawMessage
		if json.Unmarshal(data, &out) == nil {
			return out, nil
		}
	}
	out, err := load()
	if err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(out, "", "\t")
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll("./cache/requests", 0775); err != nil {
		return nil, err
	}
	return out, os.WriteFile(path, data, 0644)
}

func (c *IGDBClient) BulkFetch[T any](endpoint, query string, n int) ([]T, error) {
	key := fmt.Sprintf("%s@@%s@@%d", endpoint, query, n)
	raw, err := cached(key, func() ([]json.RawMessage, error) {
		return c.FetchAll(endpoint, pagedBodies(query, n))
	})
	if err != nil {
		return nil, err
	}
	return decode[T](raw)
}

func (c *IGDBClient) FetchIds[T any](endpoint, fields string, ids []int64) ([]T, error) {
	key := fmt.Sprintf("%s@@%s@@%v", endpoint, fields, ids)
	raw, err := cached(key, func() ([]json.RawMessage, error) {
		return c.FetchAll(endpoint, idBodies(fields, ids))
	})
	if err != nil {
		return nil, err
	}
	return decode[T](raw)
}

func collectIDs[T any](items []T, ids func(T) []int64) []int64 {
	seen := make(map[int64]struct{})
	var out []int64
	for _, item := range items {
		for _, id := range ids(item) {
			if _, ok := seen[id]; !ok {
				seen[id] = struct{}{}
				out = append(out, id)
			}
		}
	}
	return out
}

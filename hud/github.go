package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// hub reads the public GitHub API. The token only raises the hourly limit:
// the page is made from what every visitor can see.
type hub struct {
	base  string
	token string
	pause time.Duration // before the second try; doubles each time
}

var errNotFound = errors.New("not found")

// fetch returns the answer to one question. It tries again when the network
// or GitHub has a bad moment.
func (h hub) fetch(path, accept string) ([]byte, error) {
	var b []byte
	var err error
	for try := range 4 {
		if try > 0 {
			time.Sleep(h.pause << (try - 1))
		}
		var again bool
		if b, again, err = h.once(path, accept); !again {
			break
		}
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return b, nil
}

func (h hub) once(path, accept string) (b []byte, again bool, err error) {
	req, err := http.NewRequest("GET", h.base+path, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", "profile-hud")
	if h.token != "" {
		req.Header.Set("Authorization", "Bearer "+h.token)
	}
	res, err := (&http.Client{Timeout: time.Minute}).Do(req)
	if err != nil {
		return nil, true, err
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusOK:
		b, err = io.ReadAll(io.LimitReader(res.Body, 32<<20))
		return b, err != nil, err
	case res.StatusCode == http.StatusNotFound, res.StatusCode == http.StatusConflict: // 409: the repository is empty
		return nil, false, errNotFound
	}
	busy := res.StatusCode >= 500 || res.StatusCode == http.StatusTooManyRequests || res.StatusCode == http.StatusForbidden
	return nil, busy, errors.New(res.Status)
}

func (h hub) get(path string, v any) error {
	b, err := h.fetch(path, "application/vnd.github+json")
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

// file returns a file of a public repository as it is.
func (h hub) file(user, repo, path string) ([]byte, error) {
	parts := strings.Split(path, "/")
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}
	return h.fetch("/repos/"+user+"/"+repo+"/contents/"+strings.Join(parts, "/"), "application/vnd.github.raw+json")
}

type person struct {
	Login string `json:"login"`
	Name  string `json:"name"`
}

type repo struct {
	Name        string    `json:"name"`
	URL         string    `json:"html_url"`
	Description string    `json:"description"`
	Homepage    string    `json:"homepage"`
	Language    string    `json:"language"`
	Branch      string    `json:"default_branch"`
	Topics      []string  `json:"topics"`
	Fork        bool      `json:"fork"`
	Private     bool      `json:"private"`
	Stars       int       `json:"stargazers_count"`
	Created     time.Time `json:"created_at"`
	Pushed      time.Time `json:"pushed_at"`
	License     *struct {
		ID string `json:"spdx_id"`
	} `json:"license"`
	Parent *struct {
		Owner struct {
			Login string `json:"login"`
		} `json:"owner"`
		Name string `json:"name"`
		URL  string `json:"html_url"`
	} `json:"parent"`

	files []file
}

type file struct {
	Path string `json:"path"`
	Type string `json:"type"` // blob or tree
	Size int    `json:"size"`
}

type release struct {
	Tag       string    `json:"tag_name"`
	URL       string    `json:"html_url"`
	Published time.Time `json:"published_at"`
}

package main

import (
	"errors"
	"net/url"
	"strings"
)

// Only persist the item and file IDs. Resolve a fresh media URL at playback.
func streamKey(path string) (string, error) {
	u, err := url.Parse(path)
	if err != nil {
		return "", err
	}
	_, rest, ok := strings.Cut(u.EscapedPath(), "/api/items/")
	if !ok {
		return "", errors.New("missing item path")
	}
	return rest, nil
}
func (p *Provider) resolveStream(key string) (any, error) {
	item, file, ok := strings.Cut(key, "/file/")
	if !ok {
		return nil, errors.New("invalid item path")
	}
	item, err := url.PathUnescape(item)
	if err != nil {
		return nil, err
	}
	file, err = url.PathUnescape(file)
	if err != nil {
		return nil, err
	}
	return map[string]any{"url": p.client.StreamURL(item, file), "buffered": true}, nil
}

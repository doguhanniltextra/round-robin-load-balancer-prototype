package main

import (
	"net/url"
	"sync"
)

// Backend holds the URL and health status of a single backend server
type Backend struct {
	url   *url.URL
	alive bool
	mu    sync.RWMutex
}

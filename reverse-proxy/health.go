package main

import (
	"log"
	"net/http"
	"time"
)

func (b *Backend) isAlive() bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.alive
}

func (b *Backend) setAlive(v bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.alive = v
}

// check pings the backend and marks it alive or dead
func (b *Backend) check() {
	resp, err := http.Get(b.url.String() + "/ping")
	if err != nil || resp.StatusCode != 200 {
		b.setAlive(false)
		log.Printf("[health] %s is down", b.url.Host)
		return
	}
	b.setAlive(true)
	log.Printf("[health] %s is up", b.url.Host)
}

// startHealthChecks runs check() on all backends every interval, in the background
func startHealthChecks(backends []*Backend, interval time.Duration) {
	go func() {
		for {
			for _, b := range backends {
				b.check()
			}
			time.Sleep(interval)
		}
	}()
}

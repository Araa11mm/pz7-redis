package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"example.com/pz7-redis/internal/cache"
)

const keyTTL = 10 * time.Second

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}

	c := cache.New(addr)
	defer c.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	err := c.Ping(ctx)
	cancel()
	if err != nil {
		return fmt.Errorf("connect to Redis: %w", err)
	}

	log.Printf("Connected to Redis at %s", addr)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /set", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")
		value := r.URL.Query().Get("value")

		if key == "" || value == "" {
			http.Error(w, "key and value required", http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		if err := c.Set(ctx, key, value, keyTTL); err != nil {
			redisError(w, err)
			return
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "OK: %s=%s (TTL 10s)\n", key, value)
	})

	mux.HandleFunc("GET /get", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")
		if key == "" {
			http.Error(w, "key required", http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		value, err := c.Get(ctx, key)
		if err != nil {
			redisError(w, err)
			return
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "VALUE: %s=%s\n", key, value)
	})

	mux.HandleFunc("GET /ttl", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")
		if key == "" {
			http.Error(w, "key required", http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		ttl, err := c.TTL(ctx, key)
		if err != nil {
			redisError(w, err)
			return
		}

		// go-redis возвращает специальные значения TTL
		// как time.Duration(-2) и time.Duration(-1).
		switch ttl {
		case time.Duration(-2):
			http.Error(w, "key not found", http.StatusNotFound)
			return
		case time.Duration(-1):
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			fmt.Fprintf(w, "TTL for %s: no expiration\n", key)
			return
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "TTL for %s: %v\n", key, ttl)
	})

	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Listening on :8080")
	return server.ListenAndServe()
}

func redisError(w http.ResponseWriter, err error) {
	if errors.Is(err, cache.ErrNotFound) {
		http.Error(w, "key not found", http.StatusNotFound)
		return
	}

	log.Printf("Redis error: %v", err)
	http.Error(w, "Redis unavailable", http.StatusInternalServerError)
}

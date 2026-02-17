package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/yourusername/gopherguard/internal/limiter"
	"github.com/yourusername/gopherguard/internal/proxy"
)

func main() {
	// Allow 5 requests per minute, refill 1 every 12s
	rl := limiter.NewRateLimiter(5, 0.08)

	// Forwarding requests to JSONPlaceholder as a test
	target := "https://jsonplaceholder.typicode.com"
	gatewayProxy, err := proxy.NewProxy(target)
	if err != nil {
		log.Fatal(err)
	}

	// The Middleware logic
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		if !rl.Allow() {
			http.Error(w, "Rate limit exceeded. Slow down, User!", http.StatusTooManyRequests)
			return
		}

		// Forward the request
		gatewayProxy.ServeHTTP(w, r)

		fmt.Printf("[%s] %s %s | Latency: %v\n", r.Method, r.RemoteAddr, r.URL.Path, time.Since(start))
	})

	fmt.Printf("GopherGuard Gateway started at :8080\nProxying to: %s\n", target)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
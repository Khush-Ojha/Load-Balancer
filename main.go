package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// ServerPool holds information about reachable backends
type ServerPool struct {
	backends []*Backend
	current  uint64
}

// Backend holds the data about a server
type Backend struct {
	URL          *url.URL
	Alive        bool
	mux          sync.RWMutex
	ReverseProxy *httputil.ReverseProxy
}

// SetAlive for this backend (Thread Safe)
func (b *Backend) SetAlive(alive bool) {
	b.mux.Lock()
	b.Alive = alive
	b.mux.Unlock()
}

// IsAlive returns true when backend is alive (Thread Safe)
func (b *Backend) IsAlive() bool {
	b.mux.RLock()
	alive := b.Alive
	b.mux.RUnlock()
	return alive
}

// AddBackend initializes a new backend and adds it to the pool
func (s *ServerPool) AddBackend(backendUrl string) {
	u, _ := url.Parse(backendUrl)
	proxy := httputil.NewSingleHostReverseProxy(u)

	// Custom Error Handler: If the backend errors out, mark it down immediately
	proxy.ErrorHandler = func(writer http.ResponseWriter, request *http.Request, e error) {
		log.Printf("[%s] %s\n", u.Host, e.Error())

		// Find the backend in the pool and mark it as dead
		// (In a real app, you'd map this better, but this works for demo)
		for _, b := range s.backends {
			if b.URL.Host == u.Host {
				b.SetAlive(false)
			}
		}

		writer.WriteHeader(http.StatusServiceUnavailable)
		fmt.Fprintf(writer, "Server %s is down\n", u.Host)
	}

	s.backends = append(s.backends, &Backend{
		URL:          u,
		Alive:        true,
		ReverseProxy: proxy,
	})
}

// GetNextPeer returns the next ACTIVE server to take a connection
func (s *ServerPool) GetNextPeer() *Backend {
	// Loop through all backends to find one that is Alive
	next := s.NextIndex()
	l := uint64(len(s.backends)) + next
	for i := next; i < l; i++ {
		idx := int(i % uint64(len(s.backends))) // Wrap around using modulo

		// If we find an alive backend, use it and store the index
		if s.backends[idx].IsAlive() {
			if i != next {
				atomic.StoreUint64(&s.current, uint64(idx))
			}
			return s.backends[idx]
		}
	}
	return nil
}

// NextIndex safely increments the counter
func (s *ServerPool) NextIndex() uint64 {
	return atomic.AddUint64(&s.current, 1)
}

// HealthCheck loops forever and pings servers every 20 seconds
func (s *ServerPool) HealthCheck() {
	for {
		for _, b := range s.backends {
			status := "up"
			alive := isBackendAlive(b.URL)
			b.SetAlive(alive)
			if !alive {
				status = "down"
			}
			log.Printf("%s [%s]\n", b.URL, status)
		}
		// Wait 20 seconds before checking again
		time.Sleep(20 * time.Second)
	}
}

// isBackendAlive tries to connect to the server via TCP
func isBackendAlive(u *url.URL) bool {
	timeout := 2 * time.Second
	conn, err := net.DialTimeout("tcp", u.Host, timeout)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func loadBalancer(w http.ResponseWriter, r *http.Request) {
	peer := serverPool.GetNextPeer()
	if peer != nil {
		peer.ReverseProxy.ServeHTTP(w, r)
		return
	}
	http.Error(w, "Service not available", http.StatusServiceUnavailable)
}

var serverPool ServerPool

func main() {
	// 1. Get server list from Environment Variable
	// Example input: "http://be1:80,http://be2:80,http://be3:80"
	servers := os.Getenv("SERVERS")

	// Fallback to localhost if no Env Var is found (so it still works on your machine)
	if servers == "" {
		servers = "http://localhost:8081,http://localhost:8082,http://localhost:8083"
	}

	serverList := strings.Split(servers, ",")

	for _, u := range serverList {
		serverPool.AddBackend(u)
		log.Printf("Configured server: %s\n", u)
	}

	// Start Health Check
	go serverPool.HealthCheck()

	server := http.Server{
		Addr:    ":8000",
		Handler: http.HandlerFunc(loadBalancer),
	}

	log.Printf("Load Balancer started at :8000\n")
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

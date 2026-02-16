package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

// Backend holds the data about a backend server
type Backend struct {
	URL          *url.URL
	Alive        bool
	mux          sync.RWMutex
	ReverseProxy *httputil.ReverseProxy
}

// SetAlive sets the alive status of the backend
func (b *Backend) SetAlive(alive bool) {
	b.mux.Lock()
	b.Alive = alive
	b.mux.Unlock()
}

// IsAlive returns the current alive status of the backend
func (b *Backend) IsAlive() (alive bool) {
	b.mux.RLock()
	alive = b.Alive
	b.mux.RUnlock()
	return
}

// ServerPool maintains the list of backends and the current index for round robin
type ServerPool struct {
	backends []*Backend
	current  uint64
	mux      sync.RWMutex
}

// AddBackend adds a backend to the pool
func (s *ServerPool) AddBackend(b *Backend) {
	s.mux.Lock()
	s.backends = append(s.backends, b)
	s.mux.Unlock()
}

// GetNextPeer returns the next available backend in a round-robin fashion
func (s *ServerPool) GetNextPeer() *Backend {
	s.mux.RLock()
	defer s.mux.RUnlock()
	
	n := len(s.backends)
	if n == 0 {
		return nil
	}
	next := int(atomic.AddUint64(&s.current, uint64(1)) % uint64(n))
	for i := 0; i < n; i++ {
		idx := (next + i) % n
		if s.backends[idx].IsAlive() {
			return s.backends[idx]
		}
	}
	return nil
}

// HealthCheck pings the backends periodically to update their status
func (s *ServerPool) HealthCheck() {
	s.mux.RLock()
	backends := s.backends
	s.mux.RUnlock()
	
	for _, b := range backends {
		alive := isBackendAlive(b.URL)
		b.SetAlive(alive)
	}
}

// isBackendAlive checks if a backend is responsive
func isBackendAlive(u *url.URL) bool {
	conn, err := http.Get(u.String())
	if err != nil {
		return false
	}
	defer conn.Body.Close()
	return conn.StatusCode == http.StatusOK
}

// lbHandler handles the incoming requests and proxies them to a backend
func lbHandler(w http.ResponseWriter, r *http.Request) {
	peer := serverPool.GetNextPeer()
	if peer != nil {
		peer.ReverseProxy.ServeHTTP(w, r)
		return
	}
	http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
}

var serverPool ServerPool

func syncBackends(cpUrl string) {
	for {
		resp, err := http.Get(cpUrl + "/backends")
		if err != nil {
			log.Printf("Error fetching backends from Control Plane: %v\n", err)
		} else {
			var backendUrls []string
			if err := json.NewDecoder(resp.Body).Decode(&backendUrls); err != nil {
				log.Printf("Error decoding backends: %v\n", err)
			} else {
				updateServerPool(backendUrls)
			}
			resp.Body.Close()
		}
		time.Sleep(15 * time.Second)
	}
}

func updateServerPool(urls []string) {
	serverPool.mux.Lock()
	defer serverPool.mux.Unlock()

	newBackends := []*Backend{}
	for _, u := range urls {
		serverUrl, err := url.Parse(u)
		if err != nil {
			log.Printf("Invalid backend URL: %s\n", u)
			continue
		}

		proxy := httputil.NewSingleHostReverseProxy(serverUrl)
		originalDirector := proxy.Director
		proxy.Director = func(req *http.Request) {
			originalDirector(req)
			req.Host = serverUrl.Host
		}

		newBackends = append(newBackends, &Backend{
			URL:          serverUrl,
			Alive:        true,
			ReverseProxy: proxy,
		})
	}
	serverPool.backends = newBackends
	log.Printf("Sync completed: %d backends active\n", len(serverPool.backends))
}

func main() {
	var serverList string
	var cpUrl string
	var port int
	flag.StringVar(&serverList, "backends", "", "Static backends (optional)")
	flag.StringVar(&cpUrl, "cp", "", "Control Plane URL for dynamic discovery")
	flag.IntVar(&port, "port", 8080, "Port to serve load balancer")
	flag.Parse()

	// Check env first
	if envCp := os.Getenv("CONTROL_PLANE_URL"); envCp != "" {
		cpUrl = envCp
	}

	if len(serverList) == 0 && len(cpUrl) == 0 {
		log.Fatal("Please provide static backends -backends or control plane url -cp")
	}

	if len(serverList) > 0 {
		// Initialize static backends
		urls := []string{}
		start := 0
		for i := 0; i < len(serverList); i++ {
			if serverList[i] == ',' {
				urls = append(urls, serverList[start:i])
				start = i + 1
			}
		}
		urls = append(urls, serverList[start:])
		updateServerPool(urls)
	}

	if len(cpUrl) > 0 {
		go syncBackends(cpUrl)
	}

	server := http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: http.HandlerFunc(lbHandler),
	}

	go func() {
		t := time.NewTicker(time.Second * 10)
		for range t.C {
			serverPool.HealthCheck()
		}
	}()

	log.Printf("Cloud Load Balancer started at :%d\n", port)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

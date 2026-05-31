package balancer

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"sync/atomic"
)

type Backend struct {
	URL         *url.URL
	Alive       atomic.Bool
	ActiveConns atomic.Int64
	TotalConns  atomic.Int64
	proxy       *httputil.ReverseProxy
}

func NewBackend(rawURL string) (*Backend, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}

	b := &Backend{URL: u}
	b.Alive.Store(true)

	b.proxy = httputil.NewSingleHostReverseProxy(u)

	b.proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		b.Alive.Store(false)
		http.Error(w, "Backend no disponible", http.StatusBadGateway)
	}

	return b, nil
}

func (b *Backend) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b.ActiveConns.Add(1)
	b.TotalConns.Add(1)
	defer b.ActiveConns.Add(-1)
	b.proxy.ServeHTTP(w, r)
}

type Strategy interface {
	Next(backend []*Backend) *Backend
}

type LoadBalancer struct {
	backends []*Backend
	strategy Strategy
	mu       sync.RWMutex
}

func New(strategy Strategy) *LoadBalancer {
	return &LoadBalancer{strategy: strategy}
}

func (lb *LoadBalancer) AddBackend(rawURL string) error {
	b, err := NewBackend(rawURL)
	if err != nil {
		return err
	}

	lb.mu.Lock()
	lb.backends = append(lb.backends, b)
	lb.mu.Unlock()
	return nil
}

func (lb *LoadBalancer) Backends() []*Backend {
	lb.mu.RLock()
	defer lb.mu.RUnlock()
	return lb.backends
}

func (lb *LoadBalancer) aliveBackends() []*Backend {
	lb.mu.RLock()
	defer lb.mu.RUnlock()

	var alive []*Backend
	for _, b := range lb.backends {
		if b.Alive.Load() {
			alive = append(alive, b)
		}
	}
	return alive
}

func (lb *LoadBalancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	alive := lb.aliveBackends()
	if len(alive) == 0 {
		http.Error(w, "sin backends disponibles", http.StatusServiceUnavailable)
		return
	}

	backend := lb.strategy.Next(alive)
	if backend == nil {
		http.Error(w, "sin backends disponibles", http.StatusServiceUnavailable)
		return
	}

	backend.ServeHTTP(w, r)
}

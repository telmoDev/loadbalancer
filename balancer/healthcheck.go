package balancer

import (
	"log"
	"net/http"
	"time"
)

type HealthChecker struct {
	lb       *LoadBalancer
	interval time.Duration
	timeout  time.Duration
	path     string
}

func NewHealthChecker(lb *LoadBalancer, interval time.Duration) *HealthChecker {
	return &HealthChecker{
		lb:       lb,
		interval: interval,
		timeout:  2 * time.Second,
		path:     "/health",
	}
}

func (hc *HealthChecker) Run() {
	ticker := time.NewTicker(hc.interval)
	defer ticker.Stop()

	hc.checkAll()

	for range ticker.C {
		hc.checkAll()
	}
}

func (hc *HealthChecker) checkAll() {
	for _, b := range hc.lb.Backends() {
		go hc.check(b)
	}
}

func (hc *HealthChecker) check(b *Backend) {
	client := &http.Client{Timeout: hc.timeout}

	url := b.URL.String() + hc.path

	resp, err := client.Get(url)

	wasAlive := b.Alive.Load()

	if err != nil || resp.StatusCode >= 500 {
		b.Alive.Store(false)
		if wasAlive {
			log.Printf("x backend caido: %s", b.URL)
		}
		return
	}

	b.Alive.Store(true)
	if !wasAlive {
		log.Printf("bien backend recuperado: %s", b.URL)
	}
}

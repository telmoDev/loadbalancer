package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/telmoDev/loadbalancer/balancer"
)

func main() {
	strategy := balancer.NewRoundRobin()

	lb := balancer.New(strategy)

	backends := []string{
		"http://localhost:9001",
		"http://localhost:9002",
		"http://localhost:9003",
	}

	for _, url := range backends {
		if err := lb.AddBackend(url); err != nil {
			log.Fatalf("Error agregando backend %s: %v", url, err)
		}
		log.Printf("Backend agregado: %s", url)
	}

	hc := balancer.NewHealthChecker(lb, 10*time.Second)
	go hc.Run()

	mux := http.NewServeMux()
	mux.Handle("/", lb)
	mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		type backendStatus struct {
			URL         string `json:"url"`
			Alive       bool   `json:"alive"`
			ActiveConns int64  `json:"active_conns"`
			TotalConns  int64  `json:"total_conns"`
		}

		var statuses []backendStatus
		for _, b := range lb.Backends() {
			statuses = append(statuses, backendStatus{
				URL:         b.URL.String(),
				Alive:       b.Alive.Load(),
				ActiveConns: b.ActiveConns.Load(),
				TotalConns:  b.TotalConns.Load(),
			})
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(statuses)
	})

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit
		log.Println("Apagando servidor...")
		server.Close()
	}()

	log.Println("Load balancer corriendo en :8000")
	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatal(err)
	}

}

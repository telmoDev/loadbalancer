package balancer

import "sync/atomic"

type RoundRobin struct {
	counter atomic.Uint64
}

func NewRoundRobin() *RoundRobin {
	return &RoundRobin{}
}

func (rr *RoundRobin) Next(backends []*Backend) *Backend {
	if len(backends) == 0 {
		return nil
	}

	idx := rr.counter.Add(1) % uint64(len(backends))
	return backends[idx]
}

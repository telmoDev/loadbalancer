package balancer

import "math"

type LeastConn struct{}

func NewLeastConn() *LeastConn {
	return &LeastConn{}
}

func (lc *LeastConn) Next(backends []*Backend) *Backend {
	if len(backends) == 0 {
		return nil
	}

	var best *Backend
	minConns := int64(math.MaxInt64)

	for _, b := range backends {
		conns := b.ActiveConns.Load()
		if conns < minConns {
			minConns = conns
			best = b
		}
	}

	return best
}

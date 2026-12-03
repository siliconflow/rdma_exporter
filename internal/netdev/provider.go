package netdev

import (
	"context"
	"fmt"
	"sync"
)

type statsClient interface {
	Stats(intf string) (map[string]uint64, error)
	Close()
}

type EthtoolStatsProvider struct {
	mu     sync.Mutex
	client statsClient
}

func newEthtoolStatsProvider(client statsClient) *EthtoolStatsProvider {
	return &EthtoolStatsProvider{client: client}
}

func (p *EthtoolStatsProvider) Stats(ctx context.Context, netDev string) (map[string]uint64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	type statsResult struct {
		stats map[string]uint64
		err   error
	}
	ch := make(chan statsResult, 1)
	go func() {
		p.mu.Lock()
		defer p.mu.Unlock()
		s, err := p.client.Stats(netDev)
		ch <- statsResult{stats: s, err: err}
	}()

	select {
	case r := <-ch:
		if r.err != nil {
			return nil, fmt.Errorf("read ethtool stats for %s: %w", netDev, r.err)
		}
		out := make(map[string]uint64, len(r.stats))
		for k, v := range r.stats {
			out[k] = v
		}
		return out, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (p *EthtoolStatsProvider) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.client == nil {
		return nil
	}
	p.client.Close()
	p.client = nil
	return nil
}

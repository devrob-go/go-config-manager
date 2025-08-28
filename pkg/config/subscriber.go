package config

import "sync"

// subscriberRegistry manages change subscribers.
type subscriberRegistry struct {
	mu          sync.Mutex
	subscribers []func(*Manager)
}

func (r *subscriberRegistry) add(fn func(*Manager)) {
	r.mu.Lock()
	r.subscribers = append(r.subscribers, fn)
	r.mu.Unlock()
}

func (r *subscriberRegistry) notify(m *Manager) {
	r.mu.Lock()
	subs := make([]func(*Manager), len(r.subscribers))
	copy(subs, r.subscribers)
	r.mu.Unlock()
	for _, s := range subs {
		// call in separate goroutines to avoid blocking
		go s(m)
	}
}

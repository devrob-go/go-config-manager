package config

import (
	"context"
	"sync"

	"github.com/mitchellh/mapstructure"
)

// Manager provides thread-safe access to configuration and hot-reload subscriptions.
type Manager struct {
	mu          sync.RWMutex
	data        map[string]any
	defaults    map[string]any
	loaders     []Loader
	hooks       []func(*Manager)
	validator   ValidateFunc
	subscribers subscriberRegistry
}

func newManager() *Manager {
	return &Manager{data: make(map[string]any)}
}

// OnChange registers a subscriber called on successful reload.
func (m *Manager) OnChange(fn func(*Manager)) { m.subscribers.add(fn) }

// Get returns a value by key path (dot-separated). If key empty, returns root map.
func (m *Manager) Get(key string) any {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return getByPath(m.data, key)
}

// GetString returns string value or "".
func (m *Manager) GetString(key string) string {
	if v, ok := m.Get(key).(string); ok {
		return v
	}
	return ""
}

// Unmarshal decodes configuration into the target struct using mapstructure.
func (m *Manager) Unmarshal(target any) error {
	m.mu.RLock()
	defer m.mu.RUnlock()
	decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{TagName: "mapstructure", Result: target})
	if err != nil {
		return err
	}
	return decoder.Decode(m.data)
}

// loadAll loads all loaders, merges with defaults, validates, and sets data atomically.
func (m *Manager) loadAll(ctx context.Context) error {
	merged := make(map[string]any)
	if m.defaults != nil {
		merged = deepCopyMap(m.defaults)
	}
	for _, l := range m.loaders {
		values, err := l.Load(ctx)
		if err != nil {
			return err
		}
		merged = deepMerge(merged, values)
	}
	if m.validator != nil {
		if err := m.validator(merged); err != nil {
			return err
		}
	}
	m.mu.Lock()
	m.data = merged
	m.mu.Unlock()
	// notify hooks and subscribers
	for _, h := range m.hooks {
		go h(m)
	}
	m.subscribers.notify(m)
	return nil
}

// startWatches starts watch routines for loaders that support it.
func (m *Manager) startWatches(ctx context.Context) {
	for _, l := range m.loaders {
		updates := make(chan map[string]any, 1)
		go func(loader Loader, ch <-chan map[string]any) {
			// Attempt to start watch; if not supported, return silently.
			if err := loader.Watch(ctx, (chan<- map[string]any)(updates)); err != nil {
				if _, ok := err.(ErrWatchNotSupported); ok {
					return
				}
				return
			}
		}(l, updates)

		// Apply updates serially in this goroutine
		go func(ch <-chan map[string]any) {
			for snapshot := range ch {
				// Merge snapshot on top of existing data + defaults
				m.mu.RLock()
				current := deepCopyMap(m.data)
				m.mu.RUnlock()
				updated := deepMerge(current, snapshot)
				if m.validator != nil {
					if err := m.validator(updated); err != nil {
						continue
					}
				}
				m.mu.Lock()
				m.data = updated
				m.mu.Unlock()
				for _, h := range m.hooks {
					go h(m)
				}
				m.subscribers.notify(m)
			}
		}(updates)
	}
}

// Helpers

func getByPath(root map[string]any, path string) any {
	if path == "" {
		return root
	}
	current := any(root)
	seg := ""
	for i := 0; i <= len(path); i++ {
		if i == len(path) || path[i] == '.' {
			if seg == "" {
				seg = ""
			} else {
				m, ok := current.(map[string]any)
				if !ok {
					return nil
				}
				v, exists := m[seg]
				if !exists {
					return nil
				}
				current = v
			}
			seg = ""
			continue
		}
		seg += string(path[i])
	}
	return current
}

func deepMerge(dst, src map[string]any) map[string]any {
	if dst == nil {
		dst = make(map[string]any)
	}
	for k, v := range src {
		if vMap, ok := v.(map[string]any); ok {
			if existing, ok2 := dst[k].(map[string]any); ok2 {
				dst[k] = deepMerge(existing, vMap)
			} else {
				dst[k] = deepCopyMap(vMap)
			}
			continue
		}
		dst[k] = v
	}
	return dst
}

func deepCopyMap(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	out := make(map[string]any, len(in))
	for k, v := range in {
		if m, ok := v.(map[string]any); ok {
			out[k] = deepCopyMap(m)
		} else {
			out[k] = v
		}
	}
	return out
}

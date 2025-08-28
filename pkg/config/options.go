package config

import "context"

// Option mutates Manager during initialization.
type Option func(*Manager)

// WithLoader adds a custom Loader.
func WithLoader(loader Loader) Option {
	return func(m *Manager) {
		if loader != nil {
			m.loaders = append(m.loaders, loader)
		}
	}
}

// WithDefault sets default configuration values (merged first).
func WithDefault(defaults map[string]any) Option {
	return func(m *Manager) {
		if defaults != nil {
			m.defaults = deepCopyMap(defaults)
		}
	}
}

// WithValidator registers a validation function to run after load/merge.
func WithValidator(validator ValidateFunc) Option {
	return func(m *Manager) {
		m.validator = validator
	}
}

// WithOnChange registers a hook executed after each successful reload.
func WithOnChange(hook func(*Manager)) Option {
	return func(m *Manager) { m.hooks = append(m.hooks, hook) }
}

// Load builds a Manager with provided options and loads configuration.
func Load(ctx context.Context, opts ...Option) (*Manager, error) {
	m := newManager()
	for _, opt := range opts {
		opt(m)
	}
	if err := m.loadAll(ctx); err != nil {
		return nil, err
	}
	m.startWatches(ctx)
	return m, nil
}

// MustLoad is like Load but panics on error.
func MustLoad(pathOrEmpty string, opts ...Option) *Manager {
	// pathOrEmpty is accepted for ergonomics; if provided, attach a file loader.
	if pathOrEmpty != "" {
		opts = append([]Option{WithFile(pathOrEmpty)}, opts...)
	}
	m, err := Load(context.Background(), opts...)
	if err != nil {
		panic(err)
	}
	return m
}

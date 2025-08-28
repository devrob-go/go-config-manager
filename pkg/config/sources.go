package config

import (
	"github.com/rob/go-config-manager/internal/envloader"
	"github.com/rob/go-config-manager/internal/fileloader"
)

// WithFile adds a YAML file loader.
func WithFile(path string) Option {
	return func(m *Manager) {
		if path == "" {
			return
		}
		m.loaders = append(m.loaders, fileloader.New(path))
	}
}

// WithEnv adds an environment variable loader with the given prefix.
func WithEnv(prefix string) Option {
	return func(m *Manager) {
		m.loaders = append(m.loaders, envloader.New(prefix))
	}
}

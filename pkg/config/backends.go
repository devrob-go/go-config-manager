package config

import "context"

// Loader defines a source of configuration data.
// Implementations may support Watch to stream updates; if not, return ErrWatchNotSupported.
type Loader interface {
	// Load reads configuration values and returns them as a flat or nested map.
	Load(ctx context.Context) (map[string]any, error)

	// Watch streams configuration updates. Implementations should send fully-formed
	// configuration snapshots into the provided channel when changes occur.
	// Return ErrWatchNotSupported if watching is not supported.
	Watch(ctx context.Context, updates chan<- map[string]any) error
}

// ErrWatchNotSupported is returned by loaders that do not implement watching.
type ErrWatchNotSupported struct{}

func (e ErrWatchNotSupported) Error() string { return "watch not supported" }

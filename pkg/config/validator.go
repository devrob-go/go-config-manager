package config

// ValidateFunc validates configuration map after all loaders are merged and defaults applied.
type ValidateFunc func(config map[string]any) error

package envloader

import (
	"context"
	"os"
	"strings"
)

// Loader reads environment variables with an optional prefix and converts
// them into a nested map by splitting keys on '__' (double underscore).
// Example: APP_DATABASE__HOST=localhost -> {database: {host: "localhost"}}
type Loader struct {
	Prefix string
}

func New(prefix string) *Loader { return &Loader{Prefix: prefix} }

func (l *Loader) Load(ctx context.Context) (map[string]any, error) {
	result := map[string]any{}
	upperPrefix := strings.ToUpper(l.Prefix)
	if upperPrefix != "" && !strings.HasSuffix(upperPrefix, "_") {
		upperPrefix += "_"
	}
	for _, kv := range os.Environ() {
		if upperPrefix != "" && !strings.HasPrefix(strings.ToUpper(kv), upperPrefix) {
			continue
		}
		parts := strings.SplitN(kv, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key, val := parts[0], parts[1]
		if upperPrefix != "" {
			key = strings.TrimPrefix(key, upperPrefix)
		}
		// key segments separated by '__'
		segs := strings.Split(key, "__")
		// normalize to lower-case keys
		for i := range segs {
			segs[i] = strings.ToLower(segs[i])
		}
		// build nested map
		m := result
		for i, s := range segs {
			if i == len(segs)-1 {
				m[s] = val
				break
			}
			if next, ok := m[s].(map[string]any); ok {
				m = next
			} else {
				child := map[string]any{}
				m[s] = child
				m = child
			}
		}
	}
	return result, nil
}

func (l *Loader) Watch(ctx context.Context, updates chan<- map[string]any) error {
	// Environment variable watching is not supported natively.
	return struct{ error }{error: nil}.error // nil with explicit interface method
}

var _ interface {
	Load(context.Context) (map[string]any, error)
	Watch(context.Context, chan<- map[string]any) error
} = (*Loader)(nil)

package config

import "context"

type ctxKey string

const configCtxKey ctxKey = "go-config-manager:cfg"

// WithContext injects Manager into context.
func WithContext(ctx context.Context, m *Manager) context.Context {
	return context.WithValue(ctx, configCtxKey, m)
}

// FromContext retrieves Manager from context.
func FromContext(ctx context.Context) (*Manager, bool) {
	v := ctx.Value(configCtxKey)
	if v == nil {
		return nil, false
	}
	m, ok := v.(*Manager)
	return m, ok
}

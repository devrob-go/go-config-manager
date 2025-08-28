package envloader

import (
	"context"
	"testing"
)

func TestEnvPrefixAndNesting(t *testing.T) {
	t.Setenv("APP_DATABASE__HOST", "localhost")
	t.Setenv("APP_FEATURES__BETA", "true")
	l := New("APP")
	m, err := l.Load(context.Background())
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got := m["database"].(map[string]any)["host"]; got != "localhost" {
		t.Fatalf("unexpected host: %#v", got)
	}
	if got := m["features"].(map[string]any)["beta"]; got != "true" {
		t.Fatalf("unexpected beta: %#v", got)
	}
}

package config

import (
	"context"
	"reflect"
	"sync/atomic"
	"testing"
	"time"
)

// mockLoader is a simple in-memory loader used for testing watches.
type mockLoader struct {
	data map[string]any
	ch   chan map[string]any
}

func (m *mockLoader) Load(ctx context.Context) (map[string]any, error) { return m.data, nil }
func (m *mockLoader) Watch(ctx context.Context, updates chan<- map[string]any) error {
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case v := <-m.ch:
				updates <- v
			}
		}
	}()
	return nil
}

func TestDeepMergeAndGetByPath(t *testing.T) {
	a := map[string]any{"database": map[string]any{"host": "a", "port": 1}, "feature": true}
	b := map[string]any{"database": map[string]any{"host": "b"}, "new": "x"}
	out := deepMerge(deepCopyMap(a), b)
	if got := getByPath(out, "database.host"); got != "b" {
		t.Fatalf("database.host expected b got %#v", got)
	}
	if got := getByPath(out, "database.port"); got != 1 {
		t.Fatalf("database.port expected 1 got %#v", got)
	}
	if got := getByPath(out, "new"); got != "x" {
		t.Fatalf("new expected x got %#v", got)
	}
}

func TestDefaultsAndValidator(t *testing.T) {
	var validated atomic.Int32
	m, err := Load(context.Background(),
		WithDefault(map[string]any{"service": map[string]any{"name": "api"}}),
		WithValidator(func(c map[string]any) error {
			validated.Add(1)
			if getByPath(c, "service.name") == nil {
				t.Fatalf("validator saw missing default")
			}
			return nil
		}),
	)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if validated.Load() == 0 {
		t.Fatalf("expected validator to run")
	}
	if got := m.GetString("service.name"); got != "api" {
		t.Fatalf("default not applied, got %q", got)
	}
}

func TestSubscribersAndHooks(t *testing.T) {
	// Use a mock loader that can emit updates
	var werr error
	ml := &mockLoader{data: map[string]any{"k": "v"}, ch: make(chan map[string]any, 1)}
	m, err := Load(context.Background(), WithLoader(ml), WithOnChange(func(*Manager) { /* no-op */ }))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	var called atomic.Int32
	m.OnChange(func(*Manager) { called.Add(1) })
	// mock watch impl
	go func() { werr = ml.Watch(context.Background(), ml.ch) }()
	// send update
	ml.ch <- map[string]any{"k": "v2"}
	// wait for propagation
	deadline := time.Now().Add(1 * time.Second)
	for time.Now().Before(deadline) {
		if m.GetString("k") == "v2" && called.Load() > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if m.GetString("k") != "v2" {
		t.Fatalf("expected updated value")
	}
	if called.Load() == 0 {
		t.Fatalf("expected subscriber called")
	}
	if werr != nil {
		t.Fatalf("watch error: %v", werr)
	}
}

func TestUnmarshal(t *testing.T) {
	m := &Manager{data: map[string]any{"a": 1, "nested": map[string]any{"b": "x"}}}
	var out struct {
		A      int `mapstructure:"a"`
		Nested struct {
			B string `mapstructure:"b"`
		} `mapstructure:"nested"`
	}
	if err := m.Unmarshal(&out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	want := struct {
		A      int
		Nested struct{ B string }
	}{A: 1}
	want.Nested.B = "x"
	if !reflect.DeepEqual(want, struct {
		A      int
		Nested struct{ B string }
	}{A: out.A, Nested: struct{ B string }{B: out.Nested.B}}) {
		t.Fatalf("unexpected decode: %+v", out)
	}
}

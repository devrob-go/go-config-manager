package fileloader

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadYAML(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "c.yaml")
	if err := os.WriteFile(p, []byte("a: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	l := New(p)
	m, err := l.Load(context.Background())
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if m["a"].(int) != 1 {
		t.Fatalf("expected 1 got %#v", m["a"])
	}
}

func TestWatchEmitsOnChange(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "c.yaml")
	if err := os.WriteFile(p, []byte("a: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	l := New(p)
	ch := make(chan map[string]any, 1)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := l.Watch(ctx, ch); err != nil {
		t.Fatalf("watch: %v", err)
	}
	// modify file
	if err := os.WriteFile(p, []byte("a: 2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// wait for event
	select {
	case v := <-ch:
		if v["a"].(int) != 2 {
			t.Fatalf("expected 2 got %#v", v["a"])
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("timeout waiting for update")
	}
}

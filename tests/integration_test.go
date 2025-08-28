package tests

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	cfg "github.com/rob/go-config-manager/pkg/config"
)

func writeTempFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	return path
}

func TestYAMLAndEnvLoad(t *testing.T) {
	t.Setenv("APP_DATABASE__HOST", "envhost")
	dir := t.TempDir()
	p := writeTempFile(t, dir, "config.yaml", "database:\n  host: filehost\n  port: 5432\n")

	m, err := cfg.Load(context.Background(), cfg.WithFile(p), cfg.WithEnv("APP"))
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	if got := m.GetString("database.host"); got != "envhost" {
		t.Fatalf("database.host expected envhost got %q", got)
	}
}

func TestContextHelpers(t *testing.T) {
	m, err := cfg.Load(context.Background())
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	ctx := cfg.WithContext(context.Background(), m)
	if _, ok := cfg.FromContext(ctx); !ok {
		t.Fatalf("expected to retrieve manager from context")
	}
}

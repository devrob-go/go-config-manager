package fileloader

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/fsnotify/fsnotify"
	"gopkg.in/yaml.v3"
)

// Loader reads YAML/JSON/TOML files (initially YAML only).
type Loader struct {
	path string
}

func New(path string) *Loader { return &Loader{path: path} }

func (l *Loader) Load(ctx context.Context) (map[string]any, error) {
	content, err := os.ReadFile(l.path)
	if err != nil {
		return nil, err
	}
	ext := strings.ToLower(filepath.Ext(l.path))
	switch ext {
	case ".yaml", ".yml":
		var m map[string]any
		if err := yaml.Unmarshal(content, &m); err != nil {
			return nil, err
		}
		return m, nil
	default:
		return nil, errors.New("unsupported file extension")
	}
}

func (l *Loader) Watch(ctx context.Context, updates chan<- map[string]any) error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	if err := watcher.Add(l.path); err != nil {
		_ = watcher.Close()
		return err
	}
	go func() {
		defer watcher.Close()
		for {
			select {
			case <-ctx.Done():
				return
			case ev := <-watcher.Events:
				if ev.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Rename) != 0 {
					// re-read file
					if m, err := l.Load(ctx); err == nil {
						updates <- m
					}
				}
			case <-watcher.Errors:
				// ignore watcher errors
			}
		}
	}()
	return nil
}

// Ensure Loader implements the interface shape used by pkg/config.
var _ interface {
	Load(context.Context) (map[string]any, error)
	Watch(context.Context, chan<- map[string]any) error
} = (*Loader)(nil)

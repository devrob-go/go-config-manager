package main

import (
	"context"
	"fmt"
	"time"

	cfgpkg "github.com/rob/go-config-manager/pkg/config"
)

func main() {
	cfg := cfgpkg.MustLoad("config.yaml", cfgpkg.WithEnv("APP"), cfgpkg.WithOnChange(func(m *cfgpkg.Manager) {
		fmt.Println("config reloaded: database.host=", m.GetString("database.host"))
	}))

	ctx := cfgpkg.WithContext(context.Background(), cfg)
	if c, ok := cfgpkg.FromContext(ctx); ok {
		fmt.Println("database.host=", c.GetString("database.host"))
	}

	cfg.OnChange(func(m *cfgpkg.Manager) {
		fmt.Println("subscriber: database.host=", m.GetString("database.host"))
	})

	// Keep running to observe hot reloads
	for {
		time.Sleep(5 * time.Second)
	}
}

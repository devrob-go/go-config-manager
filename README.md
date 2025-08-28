## go-config-manager

A lightweight, extensible configuration manager for Go with multiple sources, hot reload (file), context helpers, validation hooks, and a clean API.

### Installation

```bash
go get github.com/rob/go-config-manager
```

### Quick Start

```go
cfg := config.MustLoad("config.yaml",
    config.WithEnv("APP"),
    config.WithDefault(map[string]any{
        "database": map[string]any{"host": "localhost", "port": 5432},
    }),
    config.WithOnChange(func(m *config.Manager) {
        fmt.Println("config reloaded:", m.GetString("database.host"))
    }),
)

dbHost := cfg.GetString("database.host")
```

### Features

- Multiple sources: YAML file, ENV (prefix-based)
- Hot reload: `fsnotify` watches file changes and applies updates atomically
- Thread-safe getters and `Unmarshal`
- Validation hook and defaults
- Context helpers (`WithContext`, `FromContext`)
- Subscription API via `OnChange`

### ENV Mapping

Keys split by `__` (double underscore) to indicate nesting, and normalized to lower-case.

Example:

```bash
APP_DATABASE__HOST=127.0.0.1
APP_FEATURES__BETA=true
```

Becomes:

```yaml
database:
  host: 127.0.0.1
features:
  beta: "true"
```

### Example App

Run the example:

```bash
go run ./cmd/example
```

Edit `cmd/example/config.yaml` while it runs to see hot reload logs.

### Testing

Run the full test suite with coverage:

```bash
go test ./... -cover
```

Current coverage targets the core manager, file watcher, and env loader.

### Extendability

Implement the `Loader` interface to add new backends (Vault, Consul, Etcd, etc.).

### License

MIT



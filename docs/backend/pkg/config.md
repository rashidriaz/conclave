# config (`internal/config`)

Typed configuration: a `Config` struct per module, YAML-backed with environment-variable
override. No service should read a raw env var ad hoc.

## API

```go
cfg, err := config.Load(path) // path: a YAML file; missing is not an error
cfg.Database.URL              // "" if neither the YAML nor CONCLAVE_DATABASE_URL set it
```

`Database.URL` is overridden by `CONCLAVE_DATABASE_URL` if set (env always wins over YAML).

## Adding a field

Add it to the relevant section struct (or a new section struct) with a `yaml:"..."` tag, then
add its env-var override line in `Load` - each is listed out explicitly rather than driven by a
reflection+tag scanner (see the ponytail note in `config.go`: add a generic mechanism only once
this list grows past a handful of fields).

## Who uses it

`internal/app.go`'s Wails `Startup` - `config.Load(filepath.Join(userConfigDir, "conclave",
"config.yaml"))`.

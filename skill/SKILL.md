---
name: aago
description: >-
  Guides work on the aago Go framework (stdlib httpsvr, yaml aconfig, aa.App)
  and aago-tool scaffolding/demos. Use when editing aa/, pkg/, aago-tool/,
  creating apps/routes/controllers, boot/config, gRPC demos, or when the user
  mentions aago, httpsvr, Party, aconfig, createapp, or ErrorAsStatus.
---

# AaGo

Go web/microservice framework: `net/http` router with Iris-like Party API, YAML config, typed business errors. Module `github.com/aarioai/aago`. Related: [aago-driver](https://github.com/aarioai/aago-driver), [aago-tool](https://github.com/aarioai/aago-tool), [opt/aa-posix-lib](https://github.com/aarioai/opt).

Read this skill before changing HTTP, config, boot, or generating apps. For code templates see [patterns.md](patterns.md). For layout and demos see [reference.md](reference.md).

## Hard rules

| DO | DON'T |
|----|--------|
| Use `aa/httpsvr` (`NewRouter`, `Party`, `Context`) | Import Iris / kataras |
| Use YAML via `aa/aconfig` | Bring back ini loaders |
| Controllers: `defer ctx.Next()`, `FirstError`, `TryWrite` / `WriteE` | Invent `WriteDTO` (private `writeDTO` only) |
| Auth in `Use` / `Party(..., auth)` | Auth in `UseRouter` (runs on 404/405 too) |
| Shell: bash + **LF**, `. /opt/aa/lib/aa-posix-lib.sh` | CRLF scripts; reinvent aa-posix helpers |
| Keep `pkg/` stateless utilities | Put app/business state in `pkg/` |
| Prefer body `code`/`msg` errors; clients opt into ErrorAsStatus | Always map business errors to HTTP status |

## Open first

1. `README_说明.md` (architecture)
2. `aa/app.go`, `aa/httpsvr/router.go`, `aa/httpsvr/context.go`
3. `aa/aconfig/` (`base.go`, `parse_yaml.go`, `env.go`)
4. `aa/ae/error.go`, `aa/ae/codes.go`
5. Demo: `aago-tool/demo/project/simple/` (HTTP) or `.../microservice/` (gRPC)
6. Scaffold: `../cmd/cmd`, `../project/createapp.sh`

Root `demo/` is incomplete — use `aago-tool/demo/`.

## Middleware chain

Matched request: `UseRouter… → Use… → handlers… → Done…`

- `UseRouter`: every request (Recover, RequestID, AccessLog, CORS)
- `Use` / `Party(..., mw)`: after match
- Handlers must `ctx.Next()` for `Done` to run; `StopExecution()` / no `Next` skips the rest

## Routes

```go
p := parent.Party("/v1")
p.Get("/users/{uid:uint64}", bs.GetUser)
authed := parent.Party("/v1/authed", w.Auth)
```

Path params: `{name}` or `{name:type}`. Types: `string`, `bool`, `int`/`int8`…`int64`, `uint`/`uint8`…`uint64`, `alphabetical`, `uuid`, `email`/`mail`, `weekday`. Params also resolve via Query helpers (`ctx.QueryUint64("uid")`).

## Responses & errors

Default JSON: `{ "code": 0, "msg": "OK", "data": ... }`.

| API | Use |
|-----|-----|
| `WriteData` / `TryWrite` / `WriteE` | DTO success / error |
| `FirstError(es...)` | First `*ae.Error` → write and return |
| `WriteString` | Raw body (e.g. `"PONG"`) |

ErrorAsStatus (HTTP status instead of body-only codes): header `X-Error-As-Status=true`, query `x-error-as-status=true`, or `ctx.ErrorAsStatus = true`.

Services return `(data, *ae.Error)` or `*ae.Error`. Treat locked `ae.Error*` constants as immutable.

## Config

- `aconfig.New(path, processor)` → flatten YAML to dotted `map[string]string`
- Lookup: runtime overrides → YAML → text configs (`text_config_dirs`)
- Envs: `local`, `development`, `test`, `staging`, `production` (+ aliases)
- Sibling maps inherit `DEFAULT`; `__DELETED__` drops inherited keys
- Naming: `app_foo` → `app.foo`, `svc_bar` → `svc.bar`
- Local: `-config ./config/app-local.yaml`

## Bootstrap

`main` → `boot.Boot` → `aconfig.New` → `aa.New(...).WithLog(...)` → `register(app)` (HTTP Settings) → `router.Serve` → signal → `GlobalCancel` → close pools.

One process may host many `/app/<name>`; split mature apps later.

## aago-tool

```bash
# copy aago-tool/cmd/cmd into <project>/cmd/ first
./cmd/cmd new <app_name>
./cmd/cmd protoc [version]   # default 29.3
./cmd/cmd build [dst]
```

Scripts source `/opt/aa/lib/aa-posix-lib.sh`. createapp layout and module folders: see [reference.md](reference.md).

## When implementing

1. Mirror patterns in `aago-tool/demo/project/simple` (or microservice for gRPC).
2. Prefer existing `httpsvr` / `ae` / `aconfig` APIs over new wrappers.
3. After route/controller changes, run relevant `go test` under `aa/...` or the demo module.
4. New shell under `aago-tool/cmd/`: LF only, use `Info`/`Panic`/`Usage`/`AbsDir` from aa-posix-lib.
5. API docs from routes: `aago-tool/api-doc` (`go run . -project <root> -out doc/api`) or `./cmd/cmd-base.sh <root> api-doc`.

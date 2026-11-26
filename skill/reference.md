# AaGo reference

## Repo layout

```
aago/
├── aa/                 # Framework core
│   ├── app.go          # aa.App
│   ├── httpsvr/        # Router, Party, Context, middleware, DTO responses
│   ├── httpsvr/atype/  # QueryAtype / BodyAtype helpers
│   ├── aconfig/        # YAML config, env, Consul/gRPC helpers
│   ├── acontext/       # Context bind, RequestID, health keys
│   ├── ae/             # Business errors / status codes
│   ├── alog/           # Logging
│   ├── atype/ aenum/   # Domain types & enums
│   └── helpers/debug/
├── pkg/                # Stateless helpers (afmt, httpc, nets, …)
├── aago-tool/         # Nested repo: scaffold + demos
│   ├── api-doc/        # Go CLI: router → OpenAPI / Swagger / api.md
│   ├── cmd/            # cmd-base, createapp, protoc, api-doc, git-push
│   ├── skill/          # Cursor skill for this framework
│   └── demo/project/   # tutorial | simple | microservice
├── demo/               # Incomplete stub — ignore for demos
├── go.mod              # module github.com/aarioai/aago
└── README_说明.md
```

## aa.App

```go
type App struct {
	Config        *aconfig.Config
	Log           alog.LogInterface
	LogWriter     *debug.LogWriter
	HTTP          *httpsvr.Settings
	GlobalContext acontext.Context
	GlobalCancel  context.CancelFunc
}
```

## createapp layout

Generated project roots: `app/`, `boot/`, `config/`, `doc/`, `maintain/`, `proto/`, `router/{middleware,party}/`, `sdk/`, `main.go`.

Per app under `app/<name>/`: `bo`, `cache`, `conf`, `entity/{mo,po}`, `enum`, `grpc`, `job/`, `module/{bs,cms,ss,task}/{controller,dto,model}`, `mservice`, `private`, `service`.

Config section from name: `app_foo` → `app.foo`, `svc_bar` → `svc.bar`.

## Demos

### Simple HTTP

```bash
cd aago-tool/demo/project/simple
go mod tidy
go run main.go
# default -config ./config/app-local.yaml
# GET http://localhost:<app.aajs.port>/ping → PONG
```

`go.mod` typically has `replace github.com/aarioai/aago => ./../../../..`.

### Microservice (gRPC)

```bash
cd aago-tool/demo/project/microservice
go mod tidy
go run main.go
# ports in config/app-local.yaml (app.luexu / svc.infra)
# Consul registration may warn and skip if Consul is down
```

### Framework tests

```bash
go test ./aa/httpsvr/...
go test ./aa/aconfig/...
go test ./aa/ae/...
```

## api-doc (OpenAPI / Swagger)

Scans `router/**/*.go` Party/Get/Post… bindings, resolves controller methods, infers Query/Body params, writes:

- `doc/api/openapi.yaml` / `openapi.json` (OpenAPI 3.0)
- `doc/api/swagger.json` (OAS3 alias for Swagger UI)
- `doc/api/api.md`

```bash
cd aago-tool/api-doc
go run . -project ../demo/project/simple -out doc/api -title simple -server http://localhost:18080

# or via cmd-base
./cmd/cmd /path/to/project api-doc doc/api
```

## Shell conventions

All `aago-tool/cmd/**/*.sh`:

1. `#!/bin/bash` + `set -euo pipefail` (or rely on lib `set -eu`)
2. `. /opt/aa/lib/aa-posix-lib.sh`
3. **LF line endings only** (CRLF → `not found`)
4. Prefer `Info`, `Warn`, `Panic`, `Usage`, `AbsDir`, `AbsPath`, `ParentDir`, `CdOrPanic`, `MkdirsOrPanic`

## Response / error APIs (quick)

| Method | Role |
|--------|------|
| `WriteData(a)` | Success DTO |
| `TryWrite(a, e)` | Error → `WriteE`, else `WriteData` |
| `WriteE(e)` | Body from `*ae.Error` |
| `FirstError(es...)` | First non-nil error written |
| `WriteOK` / `WriteCode` / `WriteMsg` | Shortcuts |
| `httpsvr.JsonE(ctx, e)` | JSON error without continuing chain |

HTTP status for errors only when ErrorAsStatus is enabled (header/query/ctx flag). Codes: `aa/ae/codes.go`.

## More docs in repo

- `../project/README.md` — createapp
- `../project/template/router_README.md` — httpsvr middleware/Party
- `../README_说明.md` — cmd entry

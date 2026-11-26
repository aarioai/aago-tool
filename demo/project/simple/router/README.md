# httpsvr Router

Native `net/http` router for aago. Iris-compatible Party / middleware API, no Iris dependency.

## Middleware (Iris model)

| Method | When it runs | Scope |
|--------|--------------|-------|
| `UseRouter` | **Before route matching**, every request including 404/405 | Whole router |
| `Use` | Begin of matched route chain | That party and nested parties |
| `Done` | End of matched route chain (handler must call `Next`) | That party and nested parties |
| `Party(..., mw...)` | Same as `Use` on the child party | That party and nested parties |
| `Get/Post/...(..., handlers...)` | Route handlers (variadic) | One route |

Full chain for a matched request:

`UseRouter… → Use… → route handlers… → Done…`

```go
rt := httpsvr.NewRouter() // or httpsvr.New()
rt.UseHooks(app.HTTP)
rt.UseRouter(httpsvr.Recover, httpsvr.RequestID, httpsvr.AccessLog) // always run
rt.Use(globalBegin)
rt.Done(globalEnd)

api := rt.Party("/api", auth) // auth is Use on this party
api.Get("/users/{uid:uint64}", listUsers)
api.Post("/login", validate, login) // multi-handler

ae.PanicOnErrs(rt.Run(":8080"))
```

**Request `/api/users/42` sequence:**
1. Recover → RequestID → AccessLog (outer `UseRouter`)
2. globalBegin (`Use`)
3. auth (party `Use`)
4. listUsers
5. globalEnd (`Done`) — only if each previous handler called `Next()`

Call `ctx.Next()` to continue. Return without `Next`, or call `ctx.StopExecution()`, to skip the rest (including `Done`).

`UseRouter` is for filters that must see every request (CORS, recover, access log). Auth belongs in `Use` / `Party(..., auth)`.

## Parties

```go
rt := httpsvr.NewRouter()
v1 := rt.Party("/v1")
authed := v1.Party("/authed", auth)

v1.Get("/ping", ping)
authed.Get("/me", me)

rt.PartyFunc("/admin", func(p *httpsvr.Party) {
    p.Use(adminAuth)
    p.Get("/", adminHome)
})
```

Also: `Any`, `Options`, `Connect`, `Trace`, `Handle`, `UseOnce`, `Reset`, `OnErrorCode`, `OnAnyErrorCode`, `Listen` / `Run`, `Shutdown`.

First matching route wins. A path that matches another method returns `405` with `Allow`. Unknown paths return `404` (override with `OnErrorCode`).

## Path parameters

Patterns use `{name}` or `{name:type}`. Supported types:

`bool`, `int8`/`int16`/`int32`/`int`/`int64`, `uint8`/`uint16`/`uint32`/`uint`/`uint64`, `string`, `alphabetical`, `uuid`, `email`/`mail`, `weekday`

Parsed values are typed (`uint64`, `int`, …). Read with `ctx.Params().GetString` / `GetUint64` / `GetInt` / …

## Built-in middleware

- `Recover` — panic → 500
- `RequestID` — `X-Request-Id` header and value bag
- `AccessLog` — method, path, status, duration
- `CORS(CORSOptions)` — preflight and origin headers (register with `UseRouter`)

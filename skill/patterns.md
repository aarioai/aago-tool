# AaGo code patterns

Canonical snippets. Prefer these over inventing new shapes.

## Router serve

```go
rt := httpsvr.NewRouter()
rt.UseHooks(app.HTTP)
rt.UseRouter(httpsvr.Recover, httpsvr.RequestID, httpsvr.AccessLog)
w := middleware.New(app)
party.RegisterAaJS(app, rt, w)
port := app.Config.GetString(serviceName + ".port")
ae.PanicOnErrs(rt.Run(":" + port))
```

## Party registration

```go
func registerAaJSV1(app *aa.App, parent *httpsvr.Router, w *middleware.Middleware) {
	p := parent.Party("/v1")
	bs := controller.New(app)
	p.Get("/users/{uid:uint64}", bs.GetUser)
	p.Post("/login", bs.PostLogin)
}                                                                                                                                            

func registerAaJSV1Authed(app *aa.App, parent *httpsvr.Router, w *middleware.Middleware) {
	p := parent.Party("/v1/authed", w.Auth)
	bs := controller.New(app)
	p.Put("/users/{uid:uint64}", bs.PutUser)
}
```

## Auth middleware

```go
func (w *Middleware) Auth(ctx *httpsvr.Context) {
	auth := ctx.GetHeader("Authorization")
	if auth != "Bearer helloworld" {
		_ = httpsvr.JsonE(ctx, ae.ErrorUnauthorized)
		return // no Next → stop chain
	}
	ctx.Next()
}
```

## Controller

```go
func (c *Controller) GetUser(ctx *httpsvr.Context) {
	defer ctx.Next()
	uid, e0 := ctx.QueryUint64("uid")
	if e := ctx.FirstError(e0); e != nil {
		return
	}
	ctx.TryWrite(c.s.User(ctx.StdContext(), uid))
}
```

## Service

```go
func (s *Service) User(ctx context.Context, uid uint64) (any, *ae.Error) {
	// ...
	return data, nil
	// or: return nil, ae.NewError(ae.NotFound, "user not found")
}
```

## Boot init

```go
cfg, err := aconfig.New(configPath, configValueProcessor)
ae.PanicOnErrs(err)
logLevel := alog.NameToLevel(cfg.GetString("log_level", "info"))
app := aa.New(ctx, cancel, cfg).WithLog(alog.NewDefaultLog(logLevel))
register(app) // wire app.HTTP Settings / ErrorHandler
```

## Config read

```go
port := app.Config.GetString("app.aajs.port")
env := app.Config.Env
```

## YAML shape (local)

```yaml
env: local
log_level: info
app:
  aajs:
    port: "18080"
driver:
  redis:
    DEFAULT:
      addr: "127.0.0.1:6379"
```

Dotted keys after flatten: `app.aajs.port`, `driver.redis.DEFAULT.addr`.

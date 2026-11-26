# httpsvr 路由

基于 `net/http` 的原生路由，API 对齐 Iris Party / 中间件，无 Iris 依赖。

## 中间件（Iris 模型）

| 方法 | 执行时机 | 作用范围 |
|------|----------|----------|
| `UseRouter` | **路由匹配之前**，含 404/405 | 整个 Router |
| `Use` | 匹配成功后的链首 | 该 Party 及子 Party |
| `Done` | 匹配成功后的链尾（需 handler 调用 `Next`） | 该 Party 及子 Party |
| `Party(..., mw...)` | 等同于子 Party 上的 `Use` | 该 Party 及子 Party |
| `Get/Post/...(..., handlers...)` | 路由 handlers（可变参数） | 单条路由 |

匹配成功后的完整链路：

`UseRouter… → Use… → 路由 handlers… → Done…`

```go
rt := httpsvr.NewRouter() // 或 httpsvr.New()
rt.UseHooks(app.HTTP)
rt.UseRouter(httpsvr.Recover, httpsvr.RequestID, httpsvr.AccessLog) // 始终执行
rt.Use(globalBegin)
rt.Done(globalEnd)

api := rt.Party("/api", auth) // auth 作为该组的 Use
api.Get("/users/{uid:uint64}", listUsers)
api.Post("/login", validate, login) // 多 handler

ae.PanicOnErrs(rt.Run(":8080"))
```

**请求 `/api/users/42` 顺序：**
1. Recover → RequestID → AccessLog（`UseRouter`）
2. globalBegin（`Use`）
3. auth（Party `Use`）
4. listUsers
5. globalEnd（`Done`）— 仅当前面的 handler 都调用了 `Next()`

调用 `ctx.Next()` 继续；不调用或使用 `ctx.StopExecution()` 则跳过后续（含 `Done`）。

全局过滤器（CORS / recover / 访问日志）用 `UseRouter`；鉴权放在 `Use` / `Party(..., auth)`。

## Party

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

另有：`Any`、`Options`、`Connect`、`Trace`、`Handle`、`UseOnce`、`Reset`、`OnErrorCode`、`OnAnyErrorCode`、`Listen`/`Run`、`Shutdown`。

先匹配先生效。路径存在但方法不对返回 `405`（带 `Allow`）；未知路径 `404`（可用 `OnErrorCode` 覆盖）。

## 路径参数

`{name}` 或 `{name:type}`。支持类型：

`bool`，`int8`/`int16`/`int32`/`int`/`int64`，`uint8`/`uint16`/`uint32`/`uint`/`uint64`，`string`，`alphabetical`，`uuid`，`email`/`mail`，`weekday`

解析结果带类型。用 `ctx.Params().GetString` / `GetUint64` / `GetInt` 等读取。

## 内置中间件

- `Recover` — panic → 500
- `RequestID` — `X-Request-Id` 与 Values
- `AccessLog` — method、path、status、耗时
- `CORS(CORSOptions)` — 预检与跨域头（用 `UseRouter` 注册）

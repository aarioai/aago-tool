# simple API

Generated from aago httpsvr router + controller sources.

| Method | Path | Summary | Auth | Handler |
|--------|------|---------|------|---------|
| `GET` | `/health` | alive health. want response status code? try /health?x-error-as-status=true |  | Health (`app/app_aajs/module/bs/controller/health.go`) |
| `GET` | `/health/ready` | service ready. want response status code? try /health?x-error-as-status=true |  | HealthReady (`app/app_aajs/module/bs/controller/health.go`) |
| `GET` | `/ping` | /ping |  | Ping (`app/app_aajs/module/bs/controller/health.go`) |
| `GET` | `/ping/mysql` | /ping/mysql |  | PingMySQL (`app/app_aajs/module/bs/controller/health.go`) |
| `GET` | `/ping/redis` | /ping/redis |  | PingRedis (`app/app_aajs/module/bs/controller/health.go`) |
| `HEAD` | `/v1/auth/access_token` | detect access token validate |  | HeadUserToken (`app/app_aajs/module/bs/controller/login.go`) |
| `PUT` | `/v1/auth/access_token` | refresh access token |  | GrantUserToken (`app/app_aajs/module/bs/controller/login.go`) |
| `POST` | `/v1/authed/users` | /v1/authed/users | yes | PostUser (`app/app_aajs/module/bs/controller/user.go`) |
| `DELETE` | `/v1/authed/users/{uid}` | /v1/authed/users/{uid} | yes | DeleteUser (`app/app_aajs/module/bs/controller/user.go`) |
| `PATCH` | `/v1/authed/users/{uid}` | /v1/authed/users/{uid} | yes | PatchUser (`app/app_aajs/module/bs/controller/user.go`) |
| `PUT` | `/v1/authed/users/{uid}` | /v1/authed/users/{uid} | yes | PutUser (`app/app_aajs/module/bs/controller/user.go`) |
| `GET` | `/v1/authed/users2` | /v1/authed/users2 | yes | GetUsers (`app/app_aajs/module/bs/controller/user.go`) |
| `GET` | `/v1/authed/users2/uid/{uid}` | /v1/authed/users2/uid/{uid} | yes | GetUsers (`app/app_aajs/module/bs/controller/user.go`) |
| `GET` | `/v1/health` | alive health |  | Health (`app/app_aajs/module/bs/controller/health.go`) |
| `GET` | `/v1/health/ready` | service is ready or not |  | HealthReady (`app/app_aajs/module/bs/controller/health.go`) |
| `POST` | `/v1/login` | password login |  | PostLogin (`app/app_aajs/module/bs/controller/login.go`) |
| `GET` | `/v1/ping` | /v1/ping |  | Ping (`app/app_aajs/module/bs/controller/health.go`) |
| `HEAD` | `/v1/restful` | /v1/restful |  | HeadRestful (`app/app_aajs/module/bs/controller/test.go`) |
| `PATCH` | `/v1/restful` | /v1/restful |  | PatchRestful (`app/app_aajs/module/bs/controller/test.go`) |
| `POST` | `/v1/restful` | /v1/restful |  | PostRestful (`app/app_aajs/module/bs/controller/test.go`) |
| `DELETE` | `/v1/restful/{id}` | /v1/restful/{id} |  | DeleteRestful (`app/app_aajs/module/bs/controller/test.go`) |
| `PUT` | `/v1/restful/{id}` | /v1/restful/{id} |  | PutRestful (`app/app_aajs/module/bs/controller/test.go`) |
| `GET` | `/v1/restful/{response}` | /v1/restful/{response} |  | GetRestful (`app/app_aajs/module/bs/controller/test.go`) |
| `GET` | `/v1/users` | /v1/users |  | GetUsersWithPaging (`app/app_aajs/module/bs/controller/user.go`) |
| `GET` | `/v1/users/page/{page}` | /v1/users/page/{page} |  | GetUsersWithPaging (`app/app_aajs/module/bs/controller/user.go`) |
| `GET` | `/v1/users/sex/{sex}` | /v1/users/sex/{sex} |  | GetUsersWithPaging (`app/app_aajs/module/bs/controller/user.go`) |
| `GET` | `/v1/users/sex/{sex}/page/{page}` | /v1/users/sex/{sex}/page/{page} |  | GetUsersWithPaging (`app/app_aajs/module/bs/controller/user.go`) |
| `GET` | `/v1/users/{uid}` | /v1/users/{uid} |  | GetUser (`app/app_aajs/module/bs/controller/user.go`) |

## GET `/health`

alive health. want response status code? try /health?x-error-as-status=true

- Package: `project/simple/app/app_aajs/module/bs/controller`
- Handler: `Health`
- Controller: `app/app_aajs/module/bs/controller/health.go`

## GET `/health/ready`

service ready. want response status code? try /health?x-error-as-status=true

- Package: `project/simple/app/app_aajs/module/bs/controller`
- Handler: `HealthReady`
- Controller: `app/app_aajs/module/bs/controller/health.go`

## GET `/ping`

/ping

- Package: `project/simple/app/app_aajs/module/bs/controller`
- Handler: `Ping`
- Controller: `app/app_aajs/module/bs/controller/health.go`

## GET `/ping/mysql`

/ping/mysql

- Package: `project/simple/app/app_aajs/module/bs/controller`
- Handler: `PingMySQL`
- Controller: `app/app_aajs/module/bs/controller/health.go`

## GET `/ping/redis`

/ping/redis

- Package: `project/simple/app/app_aajs/module/bs/controller`
- Handler: `PingRedis`
- Controller: `app/app_aajs/module/bs/controller/health.go`

## HEAD `/v1/auth/access_token`

detect access token validate

- Package: `project/simple/app/app_aajs/module/bs/controller`
- Handler: `HeadUserToken`
- Controller: `app/app_aajs/module/bs/controller/login.go`

## PUT `/v1/auth/access_token`

refresh access token

- Package: `project/simple/app/app_aajs/module/bs/controller`
- Handler: `GrantUserToken`
- Controller: `app/app_aajs/module/bs/controller/login.go`

### Request body (JSON)

| Name | Type | Required | Pattern |
|------|------|----------|--------|
| `grant_type` | string | yes | ^(authorization_code\|refresh_token)$ |
| `code` | string | yes |  |

## POST `/v1/authed/users`

/v1/authed/users

- Package: `project/simple/app/app_aajs/module/bs/controller`
- Handler: `PostUser`
- Controller: `app/app_aajs/module/bs/controller/user.go`
- Auth: required (bearer)

### Request body (JSON)

| Name | Type | Required | Pattern |
|------|------|----------|--------|
| `username` | string | no | ^\w+$ |
| `age` | integer(int32) | no |  |

## DELETE `/v1/authed/users/{uid}`

/v1/authed/users/{uid}

- AaGo pattern: `/v1/authed/users/{uid:uint64}`
- Package: `project/simple/app/app_aajs/module/bs/controller`
- Handler: `DeleteUser`
- Controller: `app/app_aajs/module/bs/controller/user.go`
- Auth: required (bearer)

### Parameters

| In | Name | Type | Required | Pattern |
|----|------|------|----------|--------|
| path | `uid` | integer(int64) | yes |  |

## PATCH `/v1/authed/users/{uid}`

/v1/authed/users/{uid}

- AaGo pattern: `/v1/authed/users/{uid:uint64}`
- Package: `project/simple/app/app_aajs/module/bs/controller`
- Handler: `PatchUser`
- Controller: `app/app_aajs/module/bs/controller/user.go`
- Auth: required (bearer)

### Parameters

| In | Name | Type | Required | Pattern |
|----|------|------|----------|--------|
| path | `uid` | integer(int64) | yes |  |

### Request body (JSON)

| Name | Type | Required | Pattern |
|------|------|----------|--------|
| `age` | integer(int32) | yes |  |

## PUT `/v1/authed/users/{uid}`

/v1/authed/users/{uid}

- AaGo pattern: `/v1/authed/users/{uid:uint64}`
- Package: `project/simple/app/app_aajs/module/bs/controller`
- Handler: `PutUser`
- Controller: `app/app_aajs/module/bs/controller/user.go`
- Auth: required (bearer)

### Parameters

| In | Name | Type | Required | Pattern |
|----|------|------|----------|--------|
| path | `uid` | integer(int64) | yes |  |

### Request body (JSON)

| Name | Type | Required | Pattern |
|------|------|----------|--------|
| `username` | string | yes | ^\w+$ |
| `age` | integer(int32) | no |  |

## GET `/v1/authed/users2`

/v1/authed/users2

- Package: `project/simple/app/app_aajs/module/bs/controller`
- Handler: `GetUsers`
- Controller: `app/app_aajs/module/bs/controller/user.go`
- Auth: required (bearer)

### Parameters

| In | Name | Type | Required | Pattern |
|----|------|------|----------|--------|
| query | `uid` | array<integer> | yes |  |

## GET `/v1/authed/users2/uid/{uid}`

/v1/authed/users2/uid/{uid}

- AaGo pattern: `/v1/authed/users2/uid/{uid:string}`
- Package: `project/simple/app/app_aajs/module/bs/controller`
- Handler: `GetUsers`
- Controller: `app/app_aajs/module/bs/controller/user.go`
- Auth: required (bearer)

### Parameters

| In | Name | Type | Required | Pattern |
|----|------|------|----------|--------|
| path | `uid` | string | yes |  |

## GET `/v1/health`

alive health

- Package: `project/simple/app/app_aajs/module/bs/controller`
- Handler: `Health`
- Controller: `app/app_aajs/module/bs/controller/health.go`

## GET `/v1/health/ready`

service is ready or not

- Package: `project/simple/app/app_aajs/module/bs/controller`
- Handler: `HealthReady`
- Controller: `app/app_aajs/module/bs/controller/health.go`

## POST `/v1/login`

password login

- Package: `project/simple/app/app_aajs/module/bs/controller`
- Handler: `PostLogin`
- Controller: `app/app_aajs/module/bs/controller/login.go`

### Request body (JSON)

| Name | Type | Required | Pattern |
|------|------|----------|--------|
| `account` | string | yes | ^\d+$ |
| `password` | string | yes |  |
| `state` | string | yes |  |

## GET `/v1/ping`

/v1/ping

- Package: `project/simple/app/app_aajs/module/bs/controller`
- Handler: `Ping`
- Controller: `app/app_aajs/module/bs/controller/health.go`

## HEAD `/v1/restful`

/v1/restful

- Package: `project/simple/app/app_aajs/module/bs/controller`
- Handler: `HeadRestful`
- Controller: `app/app_aajs/module/bs/controller/test.go`

## PATCH `/v1/restful`

/v1/restful

- Package: `project/simple/app/app_aajs/module/bs/controller`
- Handler: `PatchRestful`
- Controller: `app/app_aajs/module/bs/controller/test.go`

### Request body (JSON)

| Name | Type | Required | Pattern |
|------|------|----------|--------|
| `num` | integer(int32) | no |  |

## POST `/v1/restful`

/v1/restful

- Package: `project/simple/app/app_aajs/module/bs/controller`
- Handler: `PostRestful`
- Controller: `app/app_aajs/module/bs/controller/test.go`

### Request body (JSON)

| Name | Type | Required | Pattern |
|------|------|----------|--------|
| `say` | string | no |  |

## DELETE `/v1/restful/{id}`

/v1/restful/{id}

- AaGo pattern: `/v1/restful/{id:int}`
- Package: `project/simple/app/app_aajs/module/bs/controller`
- Handler: `DeleteRestful`
- Controller: `app/app_aajs/module/bs/controller/test.go`

### Parameters

| In | Name | Type | Required | Pattern |
|----|------|------|----------|--------|
| path | `id` | integer(int32) | yes |  |

## PUT `/v1/restful/{id}`

/v1/restful/{id}

- AaGo pattern: `/v1/restful/{id:int}`
- Package: `project/simple/app/app_aajs/module/bs/controller`
- Handler: `PutRestful`
- Controller: `app/app_aajs/module/bs/controller/test.go`

### Parameters

| In | Name | Type | Required | Pattern |
|----|------|------|----------|--------|
| path | `id` | integer(int32) | yes |  |

### Request body (JSON)

| Name | Type | Required | Pattern |
|------|------|----------|--------|
| `say` | string | no |  |

## GET `/v1/restful/{response}`

/v1/restful/{response}

- AaGo pattern: `/v1/restful/{response:string}`
- Package: `project/simple/app/app_aajs/module/bs/controller`
- Handler: `GetRestful`
- Controller: `app/app_aajs/module/bs/controller/test.go`

### Parameters

| In | Name | Type | Required | Pattern |
|----|------|------|----------|--------|
| path | `response` | string | yes |  |
| query | `hello` | string | no |  |

## GET `/v1/users`

/v1/users

- Package: `project/simple/app/app_aajs/module/bs/controller`
- Handler: `GetUsersWithPaging`
- Controller: `app/app_aajs/module/bs/controller/user.go`

### Parameters

| In | Name | Type | Required | Pattern |
|----|------|------|----------|--------|
| query | `page` | integer(int32) | no |  |
| query | `page_size` | integer(int32) | no |  |
| query | `page_end` | integer(int32) | no |  |
| query | `sex` | integer(int32) | no |  |

## GET `/v1/users/page/{page}`

/v1/users/page/{page}

- AaGo pattern: `/v1/users/page/{page:uint8}`
- Package: `project/simple/app/app_aajs/module/bs/controller`
- Handler: `GetUsersWithPaging`
- Controller: `app/app_aajs/module/bs/controller/user.go`

### Parameters

| In | Name | Type | Required | Pattern |
|----|------|------|----------|--------|
| path | `page` | integer(int32) | yes |  |
| query | `page` | integer(int32) | no |  |
| query | `page_size` | integer(int32) | no |  |
| query | `page_end` | integer(int32) | no |  |
| query | `sex` | integer(int32) | no |  |

## GET `/v1/users/sex/{sex}`

/v1/users/sex/{sex}

- AaGo pattern: `/v1/users/sex/{sex:uint8}`
- Package: `project/simple/app/app_aajs/module/bs/controller`
- Handler: `GetUsersWithPaging`
- Controller: `app/app_aajs/module/bs/controller/user.go`

### Parameters

| In | Name | Type | Required | Pattern |
|----|------|------|----------|--------|
| path | `sex` | integer(int32) | yes |  |
| query | `page` | integer(int32) | no |  |
| query | `page_size` | integer(int32) | no |  |
| query | `page_end` | integer(int32) | no |  |

## GET `/v1/users/sex/{sex}/page/{page}`

/v1/users/sex/{sex}/page/{page}

- AaGo pattern: `/v1/users/sex/{sex:uint8}/page/{page:uint8}`
- Package: `project/simple/app/app_aajs/module/bs/controller`
- Handler: `GetUsersWithPaging`
- Controller: `app/app_aajs/module/bs/controller/user.go`

### Parameters

| In | Name | Type | Required | Pattern |
|----|------|------|----------|--------|
| path | `sex` | integer(int32) | yes |  |
| path | `page` | integer(int32) | yes |  |
| query | `page` | integer(int32) | no |  |
| query | `page_size` | integer(int32) | no |  |
| query | `page_end` | integer(int32) | no |  |

## GET `/v1/users/{uid}`

/v1/users/{uid}

- AaGo pattern: `/v1/users/{uid:uint64}`
- Package: `project/simple/app/app_aajs/module/bs/controller`
- Handler: `GetUser`
- Controller: `app/app_aajs/module/bs/controller/user.go`

### Parameters

| In | Name | Type | Required | Pattern |
|----|------|------|----------|--------|
| path | `uid` | integer(int64) | yes |  |


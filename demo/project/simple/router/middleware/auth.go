package middleware

import (
	"github.com/aarioai/aago/aa/ae"
	"github.com/aarioai/aago/aa/httpsvr"
)

func (w *Middleware) Auth(ctx *httpsvr.Context) {
	auth := ctx.GetHeader("Authorization")
	if auth != "Bearer helloworld" {
		_ = httpsvr.JsonE(ctx, ae.ErrorUnauthorized)
		return
	}
	ctx.Next()
}

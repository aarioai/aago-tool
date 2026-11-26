package controller

import (
	"github.com/aarioai/aago/aa/acontext"
	"github.com/aarioai/aago/aa/ae"
	"github.com/aarioai/aago/aa/httpsvr"
)

func (c *Controller) Ping(ctx *httpsvr.Context) {
	defer ctx.Next()
	ctx.WriteString("PONG")
}

func (c *Controller) PingRedis(ctx *httpsvr.Context) {
	defer ctx.Next()
	ctx.WriteString(c.h.Ping(ctx.StdContext()))
}

func (c *Controller) PingMySQL(ctx *httpsvr.Context) {
	defer ctx.Next()
	ctx.WriteString(c.m.Ping(ctx.StdContext()))
}

func (c *Controller) Health(ctx *httpsvr.Context) {
	defer ctx.Next()
	// Prefer letting the client choose error-as-status via X-Error-As-Status / x-error-as-status.
	if acontext.ServHealth().IsReady() {
		ctx.WriteOK()
		return
	}
	ctx.WriteCode(ae.ServiceUnavailable)
}

func (c *Controller) HealthReady(ctx *httpsvr.Context) {
	defer ctx.Next()
	if acontext.ServHealth().IsReady() {
		ctx.WriteOK()
		return
	}
	ctx.WriteCode(ae.ServiceUnavailable)
}

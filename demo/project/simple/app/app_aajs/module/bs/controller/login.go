package controller

import (
	"net/http"

	"github.com/aarioai/aago/aa/ae"
	"github.com/aarioai/aago/aa/httpsvr"
)

func (c *Controller) PostLogin(ctx *httpsvr.Context) {
	defer ctx.Next()
	account, e1 := ctx.BodyString("account", `^\d+$`)
	password, e2 := ctx.BodyString("password")
	state, _ := ctx.BodyString("state")
	if e := ctx.FirstError(e1, e2); e != nil {
		return
	}
	ctx.TryWrite(c.s.Login(ctx.StdContext(), account, password, state))
}

func (c *Controller) HeadUserToken(ctx *httpsvr.Context) {
	defer ctx.Next()
	ctx.StatusCode(http.StatusOK)
}

func (c *Controller) GrantUserToken(ctx *httpsvr.Context) {
	defer ctx.Next()
	grantType, e0 := ctx.BodyString("grant_type", `^(authorization_code|refresh_token)$`)
	code, e1 := ctx.BodyString("code")
	if e := ae.First(e0, e1); e != nil {
		return
	}
	switch grantType {
	case "authorization_code":
	case "refresh_token":
		ctx.TryWrite(c.s.RefreshUserToken(ctx.StdContext(), code))
		return
	}
	ctx.WriteE(ae.NewBadParam("grant_type"))
}

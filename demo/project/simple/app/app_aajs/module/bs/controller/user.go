package controller

import (
	"github.com/aarioai/aago/aa/atype/aenum"
	"github.com/aarioai/aago/aa/httpsvr"
)

func (c *Controller) GetUsersWithPaging(ctx *httpsvr.Context) {
	defer ctx.Next()
	paging := ctx.QueryAtype.Paging()
	sex, e0 := ctx.QueryAtype.Sex("sex", false)
	if e := ctx.FirstError(e0); e != nil {
		return
	}

	if sex == aenum.NilSex {
		ctx.TryWrite(c.s.Users(ctx.StdContext(), paging))
		return
	}

	ctx.TryWrite(c.s.QueryUsersBySex(ctx.StdContext(), sex, paging))
}

func (c *Controller) GetUsers(ctx *httpsvr.Context) {
	defer ctx.Next()
	uids, e0 := ctx.QueryUint64s("uid", true, false)
	if e := ctx.FirstError(e0); e != nil {
		return
	}

	ctx.TryWrite(c.s.QueryUsers(ctx.StdContext(), uids))
}

func (c *Controller) GetUser(ctx *httpsvr.Context) {
	defer ctx.Next()
	uid, e0 := ctx.QueryUint64("uid")
	if e := ctx.FirstError(e0); e != nil {
		return
	}

	ctx.TryWrite(c.s.User(ctx.StdContext(), uid))
}

func (c *Controller) PostUser(ctx *httpsvr.Context) {
	defer ctx.Next()
	username, e0 := ctx.BodyString("username", `^\w+$`, false)
	age, e1 := ctx.BodyInt("age", false)
	if e := ctx.FirstError(e0, e1); e != nil {
		return
	}

	ctx.TryWrite(c.s.PostUser(ctx.StdContext(), username, age))
}

func (c *Controller) PutUser(ctx *httpsvr.Context) {
	defer ctx.Next()
	uid, e0 := ctx.QueryUint64("uid")
	username, e1 := ctx.BodyString("username", `^\w+$`)
	age, e2 := ctx.BodyInt("age", false)
	if e := ctx.FirstError(e0, e1, e2); e != nil {
		return
	}

	ctx.WriteE(c.s.PutUser(ctx.StdContext(), uid, username, age))
}

func (c *Controller) PatchUser(ctx *httpsvr.Context) {
	defer ctx.Next()
	uid, e0 := ctx.QueryUint64("uid")
	age, e1 := ctx.BodyInt("age")
	if e := ctx.FirstError(e0, e1); e != nil {
		return
	}

	ctx.WriteE(c.s.PatchUser(ctx.StdContext(), uid, age))
}

func (c *Controller) DeleteUser(ctx *httpsvr.Context) {
	defer ctx.Next()
	uid, e0 := ctx.QueryUint64("uid")
	if e := ctx.FirstError(e0); e != nil {
		return
	}

	ctx.WriteE(c.s.DeleteUser(ctx.StdContext(), uid))
}

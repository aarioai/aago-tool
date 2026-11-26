package controller

import (
	"github.com/aarioai/aago/aa/httpsvr"
)

func (c *Controller) HeadRestful(ctx *httpsvr.Context) {
	defer ctx.Next()
	ctx.StatusCode(200)
}

func (c *Controller) PostRestful(ctx *httpsvr.Context) {
	defer ctx.Next()
	say, _ := ctx.BodyString("say", false)
	ctx.WriteData(map[string]string{"say": say})
}

func (c *Controller) PutRestful(ctx *httpsvr.Context) {
	defer ctx.Next()
	id, e0 := ctx.QueryInt("id")
	say, _ := ctx.BodyString("say", false)
	if e := ctx.FirstError(e0); e != nil {
		return
	}
	ctx.WriteData(map[string]any{
		"id":  id,
		"say": say,
	})
}

func (c *Controller) PatchRestful(ctx *httpsvr.Context) {
	defer ctx.Next()
	num, _ := ctx.BodyInt("num", false)
	ctx.WriteData(map[string]int{"num": num})
}

func (c *Controller) GetRestful(ctx *httpsvr.Context) {
	defer ctx.Next()
	response, _ := ctx.QueryString("response", false)
	hello, _ := ctx.QueryString("hello", false)
	ctx.WriteData(map[string]string{
		"response": response,
		"hello":    hello,
	})
}

func (c *Controller) DeleteRestful(ctx *httpsvr.Context) {
	defer ctx.Next()
	ctx.WriteOK()
}

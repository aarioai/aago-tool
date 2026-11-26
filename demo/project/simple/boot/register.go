package boot

import (
	"github.com/aarioai/aago/aa"
	"github.com/aarioai/aago/aa/ae"
	"github.com/aarioai/aago/aa/alog"
	"github.com/aarioai/aago/aa/httpsvr"
)

// Register attaches this application's response policy.
func Register(app *aa.App) {
	register(app)
}

// register attaches this application's response policy.
func register(app *aa.App) {
	app.HTTP.SetServeContentTypes([]string{"application/json", "text/html"})

	app.HTTP.SetErrorHandler(func(ctx *httpsvr.Context, contentType string, d httpsvr.Body) (int, error, bool) {
		if d.Code == ae.NotModified {
			ctx.StatusCode(ae.NotModified)
			return 0, nil, false
		}

		dbg := ctx.Values().GetBoolDefault("_debug", false)
		if d.Code >= 500 && !dbg {
			e := ae.New(d.Code, d.Msg).WithCaller(3)
			d.Msg = "Internal Server Error" // hide server errmsg
			alog.Error(e.Text())
		}

		if contentType == httpsvr.CtHTML.String() {
			ctx.ViewData("code", d.Code)
			ctx.ViewData("msg", d.Msg)
			_ = ctx.View("error/error.html")
		}

		return 0, nil, true
	})
}

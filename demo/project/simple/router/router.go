package router

import (
	"github.com/aarioai/aago/aa"
	"github.com/aarioai/aago/aa/helpers/debug"
)

func Serve(app *aa.App, prof *debug.Profile) {
	serveHTTP(app, "app.aajs")
}

package middleware

import (
	"github.com/aarioai/aago/aa"
)

type Middleware struct {
	app *aa.App
}

func New(app *aa.App) *Middleware {
	return &Middleware{
		app: app,
	}
}

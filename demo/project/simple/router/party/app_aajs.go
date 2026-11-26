package party

import (
	"project/simple/app/app_aajs/module/bs/controller"
	"project/simple/router/middleware"

	"github.com/aarioai/aago/aa"
	"github.com/aarioai/aago/aa/httpsvr"
)

func RegisterAaJS(app *aa.App, parent *httpsvr.Router, w *middleware.Middleware) {
	p := parent.Party("/")

	bs := controller.New(app)
	p.Get("/ping", bs.Ping)
	p.Get("/ping/redis", bs.PingRedis)
	p.Get("/ping/mysql", bs.PingMySQL)

	p.Get("/health", bs.Health)            // alive health. want response status code? try /health?x-error-as-status=true
	p.Get("/health/ready", bs.HealthReady) // service ready. want response status code? try /health?x-error-as-status=true

	registerAaJSV1(app, parent, w)
	registerAaJSV1Authed(app, parent, w)
}

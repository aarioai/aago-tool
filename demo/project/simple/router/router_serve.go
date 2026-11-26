package router

import (
	"context"

	"project/simple/router/middleware"
	"project/simple/router/party"

	"github.com/aarioai/aago/aa"
	"github.com/aarioai/aago/aa/ae"
	"github.com/aarioai/aago/aa/alog"
	"github.com/aarioai/aago/aa/httpsvr"
)

func serveHTTP(app *aa.App, serviceName string) {
	rt := httpsvr.NewRouter()
	rt.UseHooks(app.HTTP)
	rt.UseRouter(httpsvr.Recover, httpsvr.RequestID, httpsvr.AccessLog)
	go func() {
		<-app.GlobalContext.Done()
		alog.Stop(serviceName)
		_ = rt.Shutdown(context.Background())
	}()

	w := middleware.New(app)
	party.RegisterAaJS(app, rt, w)

	port := app.Config.GetString(serviceName + ".port")
	ae.PanicOnErrs(rt.Run(":" + port))
}

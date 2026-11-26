package party

import (
	"project/simple/app/app_aajs/module/bs/controller"
	"project/simple/router/middleware"

	"github.com/aarioai/aago/aa"
	"github.com/aarioai/aago/aa/httpsvr"
)

func registerAaJSV1Authed(app *aa.App, parent *httpsvr.Router, w *middleware.Middleware) {
	p := parent.Party("/v1/authed", w.Auth)

	bs := controller.New(app)

	p.Get("/users2", bs.GetUsers)
	p.Get("/users2/uid/{uid:string}", bs.GetUsers)

	p.Post("/users", bs.PostUser)
	p.Put("/users/{uid:uint64}", bs.PutUser)
	p.Patch("/users/{uid:uint64}", bs.PatchUser)
	p.Delete("/users/{uid:uint64}", bs.DeleteUser)
}

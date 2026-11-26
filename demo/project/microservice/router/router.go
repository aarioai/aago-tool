package router

import (
	infragrpc "project/microservice/app/infra/grpc"
	"project/microservice/sdk/infra"

	"github.com/aarioai/aago/aa"
	"github.com/aarioai/aago/aa/ae"
	"github.com/aarioai/aago/aa/helpers/debug"
)

func Serve(app *aa.App, prof *debug.Profile) {
	// Start service infra gRPC server
	_, _, err1 := infragrpc.New(app).Serve(prof)
	ae.PanicOnErrs(err1)

	// Init service infra gRPC client (requires Consul resolver)
	if app.Config.DefaultConsul() == nil {
		prof.Fork("skip infra gRPC client: consul not configured")
		return
	}
	infra.New(app).Init(prof)
}

package boot

import (
	"os"
	"os/signal"
	"project/microservice/router"
	"syscall"

	"github.com/aarioai/aago-driver/driver"
	"github.com/aarioai/aago/aa"
	"github.com/aarioai/aago/aa/helpers/debug"
)

var (
	profile = debug.DefaultProfile()
	sigs    = make(chan os.Signal, 1)
)

func Boot(configPath string, alt bool) {
	app, ok := initApp(configPath, alt)
	if !ok {
		return
	}

	router.Serve(app, profile)
	waitTerminate(app)
}

func waitTerminate(app *aa.App) {
	// SIGINT: Ctrl + C; SIGTERM: shutdown or container stopped
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	sig := <-sigs
	app.Log.Warnf(app.GlobalContext, "terminate signal: %d", sig)
	app.GlobalCancel()
	driver.CloseAllPools(nil)
}

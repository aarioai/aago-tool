package boot

import (
	"github.com/aarioai/aago/aa"
	"github.com/aarioai/aago/aa/aconfig"
	"github.com/aarioai/aago/aa/acontext"
	"github.com/aarioai/aago/aa/ae"
	"github.com/aarioai/aago/aa/alog"
	"github.com/aarioai/aago/aa/helpers/debug"
)

var (
	ctx, cancel = acontext.WithCancel(acontext.Background())
)

func initApp(configPath string, alt bool) (*aa.App, bool) {
	cfg, err := aconfig.New(configPath, configValueProcessor)
	ae.PanicOnErrs(err)

	logLevel := alog.NameToLevel(cfg.GetString("log_level", "info"))
	app := aa.New(ctx, cancel, cfg).WithLog(alog.NewDefaultLog(logLevel))
	redirectLog(app)
	app.Config.Log()
	// loadOtherConfigs(app)

	if alt {
		return app, altFunc(app)
	}

	if !SelfTest(app) {
		return app, false
	}

	register(app)
	return app, true
}

func redirectLog(app *aa.App) {
	cfg := app.Config
	dir := cfg.GetString("log_dir")
	logBufferSize := cfg.Get("log_buffer_size").DefaultInt(0)
	logSymlink := cfg.GetString("log_symlink")
	lw, err := debug.RedirectLog(dir, 0666, logBufferSize, logSymlink)
	if err != nil {
		panic(err.Error())
	}
	app.WithLogWriter(lw)
}

func configValueProcessor(key string, value string) (string, error) { return value, nil }

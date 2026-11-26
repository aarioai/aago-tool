package job

import (
	"project/microservice/app/app_luexu/conf"

	"github.com/aarioai/aago-driver/driver/index"
	"github.com/aarioai/aago-driver/driver/mongodb"
	"github.com/aarioai/aago/aa/acontext"
	"github.com/aarioai/aago/aa/ae"
	"github.com/aarioai/aago/aa/helpers/debug"
)

var (
	mongoIndexEntities []index.Entity
)

func (s *Service) initMongodb(ctx acontext.Context, profile *debug.Profile) {
	profile.Markf("init mongodb: %s", conf.MongoCfgSection)
	mongoObj := mongodb.NewDB(s.app, conf.MongoCfgSection)
	// create table and indexes
	if len(mongoIndexEntities) > 0 {
		for _, t := range mongoIndexEntities {
			ae.PanicOn(mongoObj.ORM(t).CreateIndexes(ctx))
		}
	}
}

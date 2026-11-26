package consumer

import (
	"project/microservice/app/app_luexu/cache"
	"project/microservice/app/app_luexu/module/bs"
	"project/microservice/app/app_luexu/module/cms"
	"project/microservice/app/app_luexu/module/ss"
	"project/microservice/app/app_luexu/private"
	"project/microservice/app/app_luexu/service"
	"sync"
	"time"

	"github.com/aarioai/aago-driver/driver/index"
	"github.com/aarioai/aago-driver/driver/mongodb"
	"github.com/aarioai/aago/aa"
)

type Service struct {
	app     *aa.App
	loc     *time.Location
	h       *cache.Cache
	mongo   *mongodb.Model
	s       *service.Service
	bs      *bs.Service
	cms     *cms.Service
	ss      *ss.Service
	private *private.Service
}

var (
	svcOnce sync.Once
	svcObj  *Service
)

func New(app *aa.App) *Service {
	svcOnce.Do(func() {
		s := service.New(app)
		svcObj = &Service{
			app:     app,
			loc:     app.Config.TimeLocation,
			h:       s.Cache(),
			mongo:   s.Mongo(),
			s:       s,
			bs:      bs.New(app),
			cms:     cms.New(app),
			ss:      ss.New(app),
			private: private.New(app),
		}
	})
	return svcObj
}

func (s *Service) mo(t index.Entity) *mongodb.ORMS {
	return s.mongo.ORM(t)
}

package job

import (
	"github.com/aarioai/aago/aa/acontext"
	"github.com/aarioai/aago/aa/helpers/debug"
)

func (s *Service) Init(ctx acontext.Context, profile *debug.Profile) {
	profile.Mark("job init app:{{APP_NAME}}")

	s.initMongodb(ctx, profile)

	//go func() {
	//	for {
	//		select {
	//		case <-ctx.Done():
	//			return
	//		}
	//	}
	//}()
}

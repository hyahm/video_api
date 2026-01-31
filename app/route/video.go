package route

import (
	"api/app/handle/video"
	"api/app/module"
	"api/app/route/videomanager"

	"github.com/hyahm/xmux"
)

func VideoManagerRouter() *xmux.RouteGroup {
	videoManagerRouter := xmux.NewRouteGroup()

	videoManagerRouter.Post("/video/status/update", video.VideoStatusUpdate).
		BindJson(&video.RequestStatus{})

	videoManagerRouter.Post("/upload", video.UploadVideo).DelModule(module.CheckToken)
	videoManagerRouter.Post("/upload/image", video.UploadImage).DelModule(module.CheckToken)

	videoManagerRouter.Get("/video/{word:dir}/{string:name}", video.GetVideo).DelModule(module.CheckToken)
	videoManagerRouter.Get("/image/{word:dir}/{string:name}", video.GetImage).
		DelModule(module.CheckToken)
	// 视频列表页面
	videoManagerRouter.AddGroup(videomanager.VideoRouter())
	// 爬虫审核页面
	videoManagerRouter.AddGroup(videomanager.SpiderRouter())
	// 上传审核页面
	videoManagerRouter.AddGroup(videomanager.UploadRouter())
	// 公共池页面
	videoManagerRouter.AddGroup(videomanager.PoolRouter())
	return videoManagerRouter
}

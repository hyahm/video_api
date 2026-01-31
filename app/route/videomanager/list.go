package videomanager

import (
	"api/app/handle"
	"api/app/handle/pool"
	"api/app/handle/postparam"
	"api/app/handle/video"
	"api/app/module"

	"github.com/hyahm/xmux"
)

// 视频列表页

func VideoRouter() *xmux.RouteGroup {
	videoRouter := xmux.NewRouteGroup().AddPageKeys("video")
	// 获取视频列表 + 搜索
	videoRouter.Post("/video/list", video.VideoList).
		BindJson(&handle.Search{})

	// 通过后台创建json
	videoRouter.Post("/video/create", video.CreateJson).BindJson(video.RequestJson{})

	// 查看 json 文件
	videoRouter.Post("/postparam/get/{int:id}", postparam.Get)
	// 下载json 文件
	videoRouter.Get("/download/video/{int:id}", video.Download).DelModule(module.CheckToken)

	// 删除video
	videoRouter.Get("/video/delete", video.Delete)
	// 重新切片
	videoRouter.Post("/recut/{int:id}", pool.ReCut)
	// 重新发送到第三方
	videoRouter.Post("/resend/{int:id}", pool.ReSend)
	// 停止正在运行的
	videoRouter.Post("/delete/run/video/{int:id}", video.DeleteRun)
	return videoRouter
}

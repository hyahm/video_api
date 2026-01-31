package videomanager

import (
	"api/app/handle"
	"api/app/handle/video"

	"github.com/hyahm/xmux"
)

// 上传审核

func UploadRouter() *xmux.RouteGroup {
	uploadRouter := xmux.NewRouteGroup().AddPageKeys("upload")
	// 获取上传视频列表 + 搜索
	uploadRouter.Post("/video/upload/list", video.UploadList).BindJson(handle.Search{})
	// 上传视频审核
	uploadRouter.Post("/video/upload/audit", video.UploadAudit).BindJson(video.RequestAudit{})
	return uploadRouter
}

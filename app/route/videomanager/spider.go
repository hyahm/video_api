package videomanager

import (
	"api/api"
	"api/app/handle"
	"api/app/handle/video"
	"api/queue"

	"github.com/hyahm/xmux"
)

// 爬虫审核
func SpiderRouter() *xmux.RouteGroup {
	spiderRouter := xmux.NewRouteGroup().AddPageKeys("spider")
	// 获取爬虫视频列表 + 搜索
	spiderRouter.Post("/video/spider/list", video.SpiderList).BindJson(handle.Search{})
	// 爬虫视频的审核
	spiderRouter.Post("/video/audit", video.Audit).BindJson(video.RequestAudit{})
	// 视频旋转
	spiderRouter.Post("/video/rotate", api.RotateVideo).BindJson(queue.RequestRotate{})
	spiderRouter.Post("/video/shelves", video.VideoShelves).BindJson(video.ReqeustShelves{})

	return spiderRouter
}

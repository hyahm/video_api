package videomanager

import (
	"api/app/handle"
	"api/app/handle/video"

	"github.com/hyahm/xmux"
)

// 公共池页面
func PoolRouter() *xmux.RouteGroup {
	poolRouter := xmux.NewRouteGroup().AddPageKeys("pool")
	// 获取爬虫视频列表 + 搜索
	poolRouter.Post("/video/pool/list", video.PoolList).BindJson(handle.Search{})
	// 发布
	poolRouter.Post("/video/pool/publish", video.Publish).
		BindJson(&video.RequestPublish{})
	return poolRouter
}

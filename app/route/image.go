package route

import (
	"api/app/route/imagemanager"

	"github.com/hyahm/xmux"
)

func ImageManagerRouter() *xmux.RouteGroup {
	videoManagerRouter := xmux.NewRouteGroup()
	// 图片列表页面
	videoManagerRouter.AddGroup(imagemanager.ImageRouter())
	return videoManagerRouter
}

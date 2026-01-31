package profile

import (
	"api/app/handle/pool"
	"api/pkg"

	"github.com/hyahm/xmux"
)

// 直接发送请求页面

func SendRouter() *xmux.RouteGroup {
	sendRouter := xmux.NewRouteGroup()
	sendRouter.Post("/send/to/pool", pool.Send).BindJson(pkg.PoolStruct{})
	return sendRouter
}

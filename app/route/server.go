package route

import (
	"api/app/route/server"

	"github.com/hyahm/xmux"
)

// 服务器管理菜单
func ServerRouter() *xmux.RouteGroup {
	serverRouter := xmux.NewRouteGroup().AddPageKeys("user")
	// ftp 页面
	serverRouter.AddGroup(server.FtpRouter())
	// 服务器列表页面
	serverRouter.AddGroup(server.ServerListRouter())
	serverRouter.AddGroup(server.ResourceRouter())
	return serverRouter
}

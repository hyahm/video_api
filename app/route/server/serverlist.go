package server

import (
	"api/app/handle/server"
	"api/model"

	"github.com/hyahm/xmux"
)

// 服务器列表页
func ServerListRouter() *xmux.RouteGroup {
	// 获取爬虫视频列表 + 搜索
	serverRouter := xmux.NewRouteGroup()
	serverRouter.Post("/serverinfo/get/{int:id}", server.GetServerInfo)
	serverRouter.Post("/serverinfo/list", server.List)
	serverRouter.Post("/server/keyname", server.Map)

	//	创建 server 信息
	serverRouter.Post("/serverinfo/create", server.Create).BindJson(&model.ServerInfo{})
	// 修改 server 信息
	serverRouter.Post("/serverinfo/update", server.Update).BindJson(&model.ServerInfo{})
	// 删除 serverinfo
	serverRouter.Post("/serverinfo/delete/{int:id}", server.Delete)
	return serverRouter
}

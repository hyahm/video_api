package route

import (
	"api/app/handle"
	"api/app/handle/project"
	"api/app/handle/server"
	"api/app/handle/user"
	"api/model"

	"github.com/hyahm/xmux"
)

func PublicRouter() *xmux.RouteGroup {
	// 公共方法，无视权限
	publicRouter := xmux.NewRouteGroup()
	// 获取用户映射关系
	publicRouter.Post("/user/map", user.Map)
	// 获取管理员的用户信息,只有超级管理员才能请求这个接口，
	publicRouter.Post("/manager/keyname", user.Managers)
	// 获取管理员能管理的用户信息
	publicRouter.Post("/manager/user/keyname", user.ManagerUsers)
	// 服务器的映射
	publicRouter.Post("/server/map", server.Map)
	publicRouter.Post("/project/map", project.Map)
	// 获取 managerid
	publicRouter.Post("/manager/id/get", server.GetManagerId)
	publicRouter.Post("/manager/set", server.SetManagerId).BindJson(server.RequestSetManager{})
	// 获取发片手的用户信息，
	publicRouter.Post("/ftp/user/list", user.PublishUserMap)
	publicRouter.Post("/get/resource/map", handle.GetResourceMap)

	// 获取当前用户数据
	publicRouter.Post("/user/get/{int:id}", user.Get)
	// 修改用户信息
	publicRouter.Post("/user/update", user.Update).BindJson(&model.User{})
	return publicRouter
}

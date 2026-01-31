package route

import (
	"api/app/handle/project"
	"api/model"

	"github.com/hyahm/xmux"
)

func ProjectRouter() *xmux.RouteGroup {
	projectRouter := xmux.NewRouteGroup()
	// 权限列表， 建议直接缓存
	// 获取用户映射关系
	projectRouter.Post("/project/list", project.List)
	// 服务器的映射
	projectRouter.Post("/project/create", project.Create).BindJson(model.Project{})
	projectRouter.Post("/project/update", project.Update).BindJson(model.Project{})
	projectRouter.Get("/project/delete", project.Delete)
	projectRouter.Get("/project/get", project.Get)
	projectRouter.Get("/project/dir/{int:id}", project.GetDir)

	return projectRouter
}

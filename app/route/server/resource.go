package server

import (
	"api/app/handle"
	"api/model"

	"github.com/hyahm/xmux"
)

// ftp页
func ResourceRouter() *xmux.RouteGroup {
	resourceRouter := xmux.NewRouteGroup()
	// 获取爬虫视频列表 + 搜索
	resourceRouter.Post("/default/resource", handle.GetResourceDefault)
	resourceRouter.Post("/set/default/{int:resource_id}", handle.SetResourceDefault)
	resourceRouter.Post("/get/resources", handle.GetResources)

	resourceRouter.Post("/resource/create", handle.CreateResource).BindJson(model.Resource{})
	resourceRouter.Post("/resource/delete/{int:id}", handle.DeleteResource)
	return resourceRouter
}

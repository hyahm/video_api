package imagemanager

import (
	"api/app/handle"
	"api/app/handle/image"
	"api/app/module"

	"github.com/hyahm/xmux"
)

func ImageRouter() *xmux.RouteGroup {
	imageRouter := xmux.NewRouteGroup()
	imageRouter.Post("/image/list", image.ImageList).
		BindJson(&handle.Search{})
	// 通过后台创建image
	imageRouter.Post("/image/create", image.Create).BindJson(image.RequestJson{})
	imageRouter.Get("/download/image/{int:id}", image.Download).DelModule(module.CheckToken)
	// 删除image
	imageRouter.Get("/image/delete", image.Delete)
	imageRouter.Get("/image/{string:filename}", image.Show).DelModule(module.CheckToken)
	return imageRouter
}

package route

import (
	"api/app/handle"
	"api/app/module"
	"api/model"

	"github.com/hyahm/xmux"
)

// 服务器管理菜单
func DocRouter() *xmux.RouteGroup {
	docRouter := xmux.NewRouteGroup()
	// doc 列表
	docRouter.Post("/doc/list", handle.DocList)
	// 保存修改doc
	docRouter.Post("/doc/save", handle.DocSave).BindJson(model.Doc{})
	// 删除doc
	docRouter.Post("/doc/delete", handle.DocDelete).BindJson(model.Doc{})
	// 文档上传图片
	docRouter.Post("/update/image", handle.UploadImage)
	docRouter.Get("/show/image/{string:image}", handle.ShowImage).DelModule(module.CheckToken)
	return docRouter
}

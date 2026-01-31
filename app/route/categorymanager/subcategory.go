package categorymanager

import (
	"api/app/handle/subcategory"

	"github.com/hyahm/xmux"
)

// ftp页
func SubcateRouter() *xmux.RouteGroup {
	subcateRouter := xmux.NewRouteGroup()
	// 获取爬虫视频列表 + 搜索
	subcateRouter.Post("/subcategory/list", subcategory.SubCategoryList)
	subcateRouter.Post("/subcategory/add/{int:cid}", subcategory.SubCategoryAdd).BindJson(subcategory.RequestAddSubCategory{})
	subcateRouter.Post("/subcategory/update/{int:cid}", subcategory.SubCategoryUpdate).BindJson(subcategory.RequestUpdateSubCategory{})

	subcateRouter.Post("/subcategory/delete", subcategory.SubCategoryDelete).BindJson(subcategory.RequestDeleteSubCategory{})

	subcateRouter.Post("/subcategory/add", subcategory.Add).BindJson(subcategory.RequestCategory{})

	subcateRouter.Post("/subcategory/delete/{int:cid}/{int:id}", subcategory.Delete)
	return subcateRouter
}

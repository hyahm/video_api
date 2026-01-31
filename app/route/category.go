package route

import (
	"api/app/handle/category"
	"api/app/route/categorymanager"
	"api/model"

	"github.com/hyahm/xmux"
)

// 分类菜单

func CategoryRouter() *xmux.RouteGroup {
	categoryRouter := xmux.NewRouteGroup().AddPageKeys("category")
	//
	categoryRouter.Post("/category/isexsit", category.CategoryIsExsit).
		BindJson(&category.RequestCategoryIsExsits{})
	// 获取分类列表
	categoryRouter.Post("/category/list", category.List)
	// 增加分类列表
	categoryRouter.Post("/category/create", category.Create).BindJson(&model.Category{})
	// 修改分类列表
	categoryRouter.Post("/category/update", category.Update).BindJson(&model.Category{})

	categoryRouter.Post("/category/{int:id}", category.Get)

	categoryRouter.Post("/category/subcategory/list", category.CategorySubCategoryList)
	// 删除分类列表
	categoryRouter.Post("/category/delete/{int:id}", category.Delete)
	// 子分类管理页面
	categoryRouter.AddGroup(categorymanager.SubcateRouter())
	// categoryRouter.Post("/category/create", category.CategoryAdd).BindJson(model.Category{})
	return categoryRouter
}

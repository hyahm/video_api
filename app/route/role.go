package route

import (
	"api/app/handle/role"
	"api/model"

	"github.com/hyahm/xmux"
)

// 规则管理页面
func RoleRouter() *xmux.RouteGroup {
	roleRouter := xmux.NewRouteGroup()
	// 权限列表， 建议直接缓存
	roleRouter.Post("/perm/list", role.PermList)
	// 删除角色
	roleRouter.Post("/role/delete/{int:id}", role.Delete)
	// 角色列表
	roleRouter.Post("/role/list", role.List)
	// 创建角色
	roleRouter.Post("/role/create", role.Create).BindJson(model.Role{})
	// 更新角色
	roleRouter.Post("/role/update", role.Update).BindJson(model.Role{})
	return roleRouter
}

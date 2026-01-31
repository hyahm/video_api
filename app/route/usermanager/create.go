package usermanager

import (
	"api/app/handle/user"
	"api/model"

	"github.com/hyahm/xmux"
)

func CreateRouter() *xmux.RouteGroup {
	createRouter := xmux.NewRouteGroup()

	// 提交修改
	createRouter.Post("/user/create", user.Create).BindJson(model.User{})
	createRouter.Post("/all/permission", user.GetManagerPermission)
	return createRouter
}

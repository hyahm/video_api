package usermanager

import (
	"api/app/handle/user"

	"github.com/hyahm/xmux"
)

func ListRouter() *xmux.RouteGroup {
	listRouter := xmux.NewRouteGroup()
	listRouter.Post("/user/list", user.List)
	listRouter.Post("/user/delete/{int:id}", user.Delete)
	return listRouter
}

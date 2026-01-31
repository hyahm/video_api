package route

import (
	"api/app/route/profile"

	"github.com/hyahm/xmux"
)

func ProfleRouter() *xmux.RouteGroup {
	profileRouter := xmux.NewRouteGroup()
	// 权限列表， 建议直接缓存
	profileRouter.AddGroup(profile.MineRouter())
	profileRouter.AddGroup(profile.SendRouter())

	return profileRouter
}

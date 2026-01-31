package profile

import (
	"api/app/handle/user"

	"github.com/hyahm/xmux"
)

// 个人设置页面

func MineRouter() *xmux.RouteGroup {
	mineRouter := xmux.NewRouteGroup()
	mineRouter.Post("/profile", user.Profile)
	mineRouter.Post("/upload/head/image", user.UploadImage)
	return mineRouter
}

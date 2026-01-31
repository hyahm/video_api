package route

import (
	"api/app/route/usermanager"

	"github.com/hyahm/xmux"
)

func UserRouter() *xmux.RouteGroup {
	userRouter := xmux.NewRouteGroup().AddPageKeys("admin", "manager", "user")
	// 创建用户页面
	userRouter.AddGroup(usermanager.CreateRouter())
	// 用户管理页面
	userRouter.AddGroup(usermanager.ListRouter())
	// 用户ftp用户管理页面
	userRouter.AddGroup(usermanager.FtpUserRouter())

	return userRouter
}

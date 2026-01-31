package route

import (
	"api/app/handle"

	"github.com/hyahm/xmux"
)

// 服务器管理菜单
func DashBoardRouter() *xmux.RouteGroup {
	dbRouter := xmux.NewRouteGroup()
	dbRouter.Post("/dashboard", handle.DashBoard).BindJson(handle.RequestDashBoard{})

	dbRouter.Post("/upload/audit/failed", handle.UploadCountFailed).BindJson(handle.RequestDashBoard{})

	dbRouter.Post("/upload/audit/success", handle.UploadCountSuccess).BindJson(handle.RequestDashBoard{})
	dbRouter.Post("/ftp/audit/failed", handle.FtpCountFailed).BindJson(handle.RequestDashBoard{})
	dbRouter.Post("/ftp/audit/success", handle.FtpCountSuccess).BindJson(handle.RequestDashBoard{})

	return dbRouter
}

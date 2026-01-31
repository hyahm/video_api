package usermanager

import (
	"api/app/handle/user"
	"api/model"

	"github.com/hyahm/xmux"
)

func FtpUserRouter() *xmux.RouteGroup {
	ftpUserRouter := xmux.NewRouteGroup()
	// 获取ftp用户列表
	ftpUserRouter.Post("/ftpuser/list", user.FtpUserList)
	// 增加
	ftpUserRouter.Post("/ftpuser/create", user.FtpUserCreate).BindJson(model.FtpUser{})
	// 删除
	ftpUserRouter.Get("/ftpuser/delete", user.FtpUserDelete)
	// 修改
	ftpUserRouter.Post("/ftpuser/update", user.FtpUserUpdate).BindJson(model.FtpUser{})
	return ftpUserRouter
}

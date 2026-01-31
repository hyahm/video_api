package server

import (
	"api/app/handle/ftp"
	"api/model"

	"github.com/hyahm/xmux"
)

// ftp页
func FtpRouter() *xmux.RouteGroup {
	ftpRouter := xmux.NewRouteGroup()
	// 获取爬虫视频列表 + 搜索
	ftpRouter.Post("/ftp/list", ftp.List)
	ftpRouter.Post("/ftp/get/{int:id}", ftp.Get)
	ftpRouter.Post("/ftp/save", ftp.Save).BindJson(model.FtpServer{})
	ftpRouter.Post("/ftp/delete/{int:id}", ftp.Delete)
	return ftpRouter
}

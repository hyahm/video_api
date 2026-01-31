package route

import (
	"api/api"
	"api/app/module"

	"github.com/hyahm/xmux"
)

func ApiRouter() *xmux.RouteGroup {
	apiRouter := xmux.NewRouteGroup().DelModule(module.CheckToken)
	// 更新状态
	apiRouter.Post("/status/update", api.UpdateStatus).BindJson(api.RequestUpdateStatus{})
	// 获取规则
	apiRouter.Post("/rule/get", api.GetRuleByUserAndName).BindJson(api.RequestRule{})
	// 通过分类获取project
	apiRouter.Post("/category/subcategory/exsit", api.GetCategory).BindJson(api.RequestCate{})
	// 通过分类获取 english name
	apiRouter.Post("/category/english", api.GetEnglishByName).BindJson(api.RequestCateName{})
	// 获取用户的加密的key
	apiRouter.Post("/key/get", api.GetKey).BindJson(api.RequestKey{})

	apiRouter.Post("/video/save", api.SaveVideo).BindJson(api.RequestVideo{})
	apiRouter.Post("/image/save", api.SaveImage).BindJson(api.RequestImage{})

	// 由key的url 多出来的一个url
	apiRouter.Get("/json/key/{date}/{string:filename}", api.DownLoadKey)
	apiRouter.Get("/iv/{string:filename}", api.GetIV)
	apiRouter.Get("/mysource/{type}/{string:filename}", api.DownLoadRule)
	// 通过分类来获取服务器信息， 分类是唯一的, 服务器信息在项目里面
	apiRouter.Post("/server/info/{int:id}", api.GetServerInfo)
	apiRouter.Post("/post/url/{int:id}", api.GetPostUrl)
	apiRouter.Get("/identifier/exsits", api.ExsitsIdentifier)
	// 通过ftp的用户名获取哪个用户
	apiRouter.Post("/get/user/by/ftpuser", api.GetUser).BindJson(api.RequestFtpUser{})
	// 图片上传审核接口
	apiRouter.Post("/upload/audit/image", api.UploadImage).AddModule(module.CheckApiToken)
	apiRouter.Post("/resource/get", api.GetResource)

	apiRouter.Post("/get/project/dir", api.GetProjectDir).BindJson(api.RequestProject{})
	// 获取project的信息
	apiRouter.Post("/project/get/{int:id}", api.GetProjectDirById)

	/// ---------------------  外部api

	apiRouter.Post("/upload/m3u8url", api.DownloadM3u8).BindJson(api.RequestDownloadM3u8{}).AddModule(module.CheckApiTokenWithoutUser)

	// 回调测试
	apiRouter.Post("/cut/callback", api.Callback)
	return apiRouter
}

package app

import (
	"api/app/handle/user"
	"api/app/module"
	"api/app/route"
	"api/model"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func exit(start time.Time, w http.ResponseWriter, r *http.Request) {
	var send []byte
	var err error
	r.Body.Close()
	if r.Method == http.MethodOptions {
		return
	}
	if xmux.GetInstance(r).Response != nil && xmux.GetInstance(r).StatusCode == 200 {
		cacheKey := xmux.GetInstance(r).CacheKey

		if cacheKey != "" {
			if xmux.IsUpdate(cacheKey) {
				// 如果没有设置缓存，还是以前的处理方法
				send, err = json.Marshal(xmux.GetInstance(r).Response)
				if err != nil {
					log.Println(err)
				}
				// 如果之前是更新的状态，那么就修改
			} else {
				// 如果不是更新的状态， 那么就不用更新，而是直接从缓存取值
				send = xmux.GetCache(cacheKey)
			}
			xmux.SetCache(cacheKey, send)
			w.Write(send)
		} else {
			send, err = json.Marshal(xmux.GetInstance(r).Response)
			if err != nil {
				log.Println(err)
			}
			w.Write(send)
		}

	}
	golog.Infof("method: %s\t,remoteip: %s\turl: %s\ttime: %f\t status_code: %v\trequest: %v\t<-->response: %v\n",
		r.Method,
		r.RemoteAddr,
		r.URL.Path, time.Since(start).Seconds(), xmux.GetInstance(r).StatusCode,
		string(xmux.GetInstance(r).Body),
		string(send))
}

func Run() {
	// 运行服务
	router := xmux.NewRouter().AddModule(module.CheckToken)
	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("hello world"))
	}).DelModule(module.CheckToken)
	router.Exit = exit
	router.IgnoreSlash = true
	// 跨域
	router.SetHeader("Access-Control-Allow-Origin", goconfig.ReadString("server.cross", "*"))
	router.SetHeader("Content-Type", "application/json; charset=UTF-8")
	router.SetHeader("Access-Control-Allow-Headers", "Content-Type,authorization,Token")

	// router.AddGroup(xmux.Pprof().AddModule(pprof).DelModule(module.CheckToken))
	// 用户登录
	router.Post("/user/login", user.UserLogin).BindJson(model.RequestUser{}).DelModule(module.CheckToken)

	// 用户信息获取
	router.Post("/user/info", user.UserInfo)
	// 用户管理菜单
	router.AddGroup(route.UserRouter())
	// 视频管理菜单
	router.AddGroup(route.VideoManagerRouter())
	// 分类菜单
	router.AddGroup(route.CategoryRouter())
	// 个人设置
	router.AddGroup(route.ProfleRouter())
	// 数据可视化
	router.AddGroup(route.DashBoardRouter())
	// 服务器管理菜单
	router.AddGroup(route.ServerRouter())
	// 图片菜单
	router.AddGroup(route.ImageManagerRouter())
	// 对应切片的接口
	router.AddGroup(route.ApiRouter())
	// 规则管理菜单
	router.AddGroup(route.RuleRouter())
	// 角色管理菜单
	router.AddGroup(route.RoleRouter())
	// 文档菜单
	router.AddGroup(route.DocRouter())
	// 公共方法
	router.AddGroup(route.PublicRouter())
	// 项目管理菜单
	router.AddGroup(route.ProjectRouter())
	// chat菜单
	router.AddGroup(route.ChatRouter())
	log.Fatal(router.Run(goconfig.ReadString("server.listen", ":9999")))
}

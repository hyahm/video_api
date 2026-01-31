package module

import (
	"api/auth"
	"api/model"
	"api/resp"
	"net/http"
	"strings"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func CheckApiTokenWithoutUser(w http.ResponseWriter, r *http.Request) bool {
	token := r.Header.Get("Token")
	if token == "" {
		golog.Error("token is empty, " + r.URL.Path)
		w.Write(resp.Error("token is empty"))
		return true
	}
	// 通过token 查询uid
	uid, err := model.GetUidByToken(token)
	if err != nil {
		golog.Error(err.Error() + "---" + r.URL.Path)
		w.Write(resp.Error("token错误"))
		return true
	}
	xmux.GetInstance(r).Set("uid", uid)
	return false
}

func CheckApiToken(w http.ResponseWriter, r *http.Request) bool {
	user := r.FormValue("user")
	token := r.Header.Get("Token")
	if token == "" {
		golog.Error("token is empty, " + r.URL.Path)
		w.Write(resp.Error("token is empty"))
		return true
	}
	if user == "" {
		w.Write(resp.Error("user is empty"))
		return true
	}
	// 通过token 查询uid
	uid, err := model.GetUidByTokenAndUserName(token, user)
	if err != nil {
		golog.Error(err.Error() + "---" + r.URL.Path)
		w.Write(resp.Error("token错误"))
		return true
	}
	xmux.GetInstance(r).Set("uid", uid)
	return false
}

func CheckToken(w http.ResponseWriter, r *http.Request) bool {
	a := r.Header.Get("Authorization")
	token := &auth.Token{}
	auths := strings.Split(a, " ")
	if len(auths) <= 1 {
		golog.Error("not found Authorization, path: " + r.URL.Path)
		w.Write(AuthFailed())
		return true
	}
	if err := token.CheckJwt(auths[1]); err != nil {
		golog.Error(err)
		w.Write(AuthFailed())
		return true
	}
	xmux.GetInstance(r).Set("nickname", token.NickName)
	xmux.GetInstance(r).Set("uid", token.UID)
	if token.UID == goconfig.ReadInt64("adminId", 1) {
		return false
	}
	user := &model.User{ID: token.UID}
	err := user.GetUserById()
	if err != nil {
		golog.Error("data error ")
		w.Write(resp.Error("data error"))
		return true
	}
	// 将用户信息暴露给后面
	xmux.GetInstance(r).Set("user", user)
	pages := xmux.GetInstance(r).GetPageKeys()
	// 如果长度为0的话，说明任何人都可以访问
	if len(pages) == 0 {
		return false
	}

	roles, err := model.GetRoleByPerm(user.RoleId, user.Perm)
	if err != nil {
		golog.Error("ErrorNoPermission ")
		w.Write(resp.ErrorNoPermission())
		return true
	}
	golog.Infof("url: %s, roles: %v, pages: %v\n", r.URL.Path, roles, pages)
	for _, role := range roles {
		if _, ok := pages[role]; ok {
			return false
		}
	}
	w.Write(resp.ErrorNoPermission())
	return true
}

// func CheckPermision(w http.ResponseWriter, r *http.Request) bool {
// 	// 权限认证
// 	return false
// }

// const ManagerRoleId = "MANAGERROLEID"

// // 如果是普通用户就直接返回错误, 页面只允许管理员个超级管理员访问的
// func CheckManager(w http.ResponseWriter, r *http.Request) bool {
// 	// 判断是不是manager 用户
// 	uid := xmux.GetInstance(r).Get("uid").(int64)
// 	mid, err := model.CheckIsManager(uid)
// 	if err != nil {
// 		golog.Error(err)
// 		w.Write(resp.ErrorE(err))
// 		return true
// 	}
// 	if uid != goconfig.ReadInt64("server.adminId", 1) && uid == 0 {
// 		golog.Error("no permission")
// 		w.Write(resp.ErrorNoPermission())
// 		return true
// 	}
// 	xmux.GetInstance(r).Set(ManagerRoleId, mid)
// 	return false

// }

// // 判断用户是管理员和普通用户
// func GetManager(w http.ResponseWriter, r *http.Request) bool {
// 	uid := xmux.GetInstance(r).Get("uid").(int64)
// 	mid, err := model.CheckIsManager(uid)
// 	if err != nil {
// 		golog.Error(err)
// 		w.Write(resp.ErrorE(err))
// 		return true
// 	}

// 	xmux.GetInstance(r).Set(ManagerRoleId, mid)
// 	return false

// }

// func DefaultPermissionTemplate(w http.ResponseWriter, r *http.Request) (post bool) {
// 如果是管理员的，直接就过
// if uid == <adminId> {
// 	retrun false
// }

// pages := xmux.GetInstance(r).GetPageKeys()
// golog.Info(pages)
// // 如果长度为0的话，说明任何人都可以访问
// if len(pages) == 0 {
// 	return false
// }
// // 根据uid 获取用户权限
// // todo: get user.role
// role := ""
// // for _,page := range pages {
// // 	if
// // }
// if _, ok := pages[role]; !ok {
// 	w.Write(resp.ErrorNoPermission())
// 	return true
// }
// return false
// roles := []string{"env", "important"}
// 内置的方法最大支持8种权限，如果想要更多可以通过 GetPerm 实现
// 设置权限列表
// 	公共池操作         | pool     |
// |  2 | 爬虫审核           | spider   |
// |  3 | 上传审核           | upload   |
// |  4 | 分类操作           | category |
// |  5 | 服务器管理         | server   |
// |  6 | 用户管理           | user     |
// |  7 | ftp服务器管理      | ftp      |
// |  8 | 视频管理页         | video    |
// |  9 | 管理员             | manager
// var pl = []string{"Pool", "Spider", "Upload", "Category", "Server", "User", "Ftp", "Video"}
// // map 的key 对应页面的value  value 对应二进制位置(从右到左)
// permissionMap := make(map[string]int)
// for k, v := range pl {
// 	permissionMap[v] = k
// }
// // todo: perm  type uint8
// perm := 14
// result := xmux.GetPerm(pl, uint8(perm))
// for index, ok := range result {
// 	currFuncName := xmux.GetInstance(r).GetFuncName()
// 	if ok && strings.Contains(currFuncName, pl[index]) {

// 		return false
// 	}
// }
// no permission

// 假如权限拿到二进制对应的10进制数据是下面
// perm = 14       // 00001110   {"Delete", "Create", "Update"}
// perm = 10       // 00001010   {"Create", "Delete"}
// perm = 4        // 00000100   {"Update"}

//

//  请求/project/read     map[admin:{} project:{}]
// 判断 pages 是否存在 perm
// 注意点： 这里的页面权限本应该只会匹配到一个， 这个是对于的页面权限的值

// permMap := make(map[string]bool)

// 先拿到pl 对应名称的 索引
//         8        4        2          1
//		 delete	 update	 create		read
//  bit   0        0       0         0
/*
	用户表
	id
	1
	权限表
	id      uid   roles                       perm
	1       1     "env"                       0-15
	2       1     "important"
*/
// }

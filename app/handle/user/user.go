package user

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

type ResponseUserLogin struct {
	Token    string `json:"token"`
	NickName string `json:"nickname"`
}

func UserLogin(w http.ResponseWriter, r *http.Request) {
	// 用户登录
	req := xmux.GetInstance(r).Data.(*model.RequestUser)
	user, err := req.NewUser()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	rul := ResponseUserLogin{
		Token:    user.NewToken().MakeJwt(),
		NickName: user.NickName,
	}
	res := &resp.Response{
		Data: rul,
	}
	w.Write(res.Marshal())
}

// func GetManagerPermission(w http.ResponseWriter, r *http.Request) {
// 	// 用户登录
// 	uid := xmux.GetInstance(r).Get("uid").(int64)

// 	perms, err := model.GetAllPermission()
// 	if err != nil {
// 		golog.Error(err)
// 		w.Write(resp.ErrorE(err))
// 		return
// 	}
// 	res := &resp.Response{
// 		Data: perms,
// 	}
// 	w.Write(res.Marshal())
// }

// 获取管理员的权限列表
func GetManagerPermission(w http.ResponseWriter, r *http.Request) {
	uid := xmux.GetInstance(r).Get("uid").(int64)
	var perms []model.Permission
	var err error
	if uid == goconfig.ReadInt64("adminID", 1) {
		golog.Info("11111")
		perms, err = model.GetAllPermission()
	} else {
		golog.Info("11111")
		perms, err = model.GetManagerPermissionByUid(uid)
	}
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	res := &resp.Response{
		Data: perms,
	}
	w.Write(res.Marshal())
}

package role

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/xmux"
)

type ResponseRole struct {
	ID   int64          `json:"id"`
	Name string         `json:"name"`
	Role []*model.Pages `json:"role"`
}

type ResponseRoles struct {
	Code  int             `json:"code"`
	Msg   string          `json:"msg"`
	Roles []*ResponseRole `json:"roles"`
}

func List(w http.ResponseWriter, r *http.Request) {
	// 如果是管理员的话， 权限里面不能显示管理员权限
	uid := xmux.GetInstance(r).Get("uid").(int64)
	rr := &resp.Response{}

	all, err := model.GetAllRole(uid)
	if err != nil {
		w.Write(resp.ErrorE(err))
		return
	}
	rr.Data = all
	w.Write(rr.Marshal())
}

func PermList(w http.ResponseWriter, r *http.Request) {
	rr := &resp.Response{}
	uid := xmux.GetInstance(r).Get("uid").(int64)
	if uid != goconfig.ReadInt64("server.adminId", 1) {
		// 不是超级管理员也不是管理员， 直接返回空的
		w.Write(resp.Error("no permission"))
		return
	}
	all, err := model.GetAllPerms(uid)
	if err != nil {
		w.Write(resp.ErrorE(err))
		return
	}
	rr.Data = all
	w.Write(rr.Marshal())
}

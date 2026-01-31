package category

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func Update(w http.ResponseWriter, r *http.Request) {
	// 用户登录
	rcn := xmux.GetInstance(r).Data.(*model.Category)
	uid := xmux.GetInstance(r).Get("uid").(int64)
	// mrid := xmux.GetInstance(r).Get(module.ManagerRoleId).(int64)
	havePerm := false
	if uid == goconfig.ReadInt64("server.adminId", 1) {
		havePerm = true
	} else {
		havePerm = model.HaveUpdateCategoryPermission(uid) == nil
	}
	// 如果不相等， 除非是管理员， 或者超级管理员， 不然没权限

	if !havePerm {
		golog.Error("no permission")
		w.Write(resp.Error("no permission"))
		return
	}
	res := &resp.Response{}
	err := rcn.Update()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	res.ID = rcn.Id
	// res.Uids = rcn.Uids
	w.Write(res.Marshal())
}

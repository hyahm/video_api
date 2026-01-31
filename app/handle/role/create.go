package role

import (
	"api/cache"
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func Create(w http.ResponseWriter, r *http.Request) {
	// manager 权限最多只能有一个
	rr := xmux.GetInstance(r).Data.(*model.Role)
	isManager := false // 判断新建的用户是不是管理员
	for _, v := range rr.Roles {
		if v == cache.ManagerPermId {
			isManager = true
			break
		}
	}

	muid, err := model.ExsitsManager()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	if muid > 0 && isManager {
		w.Write(resp.Error("已经存在manager权限， 无法新增"))
		return
	}
	uid := xmux.GetInstance(r).Get("uid").(int64)
	if uid != goconfig.ReadInt64("server.adminId", 1) {
		w.Write(resp.Error("no permission"))
		return
	}
	res := &resp.Response{}

	inds, err := rr.Insert()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	res.ID = inds

	w.Write(res.Marshal())
}

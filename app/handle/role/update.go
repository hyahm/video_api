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

func Update(w http.ResponseWriter, r *http.Request) {
	uid := xmux.GetInstance(r).Get("uid").(int64)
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
	if muid > 0 && rr.ID != muid && isManager {
		w.Write(resp.Error("已经存在manager 权限， 无法新增"))
		return
	}
	if uid != goconfig.ReadInt64("server.adminId", 1) {
		w.Write(resp.Error("no permission"))
		return
	}
	res := &resp.Response{}
	if rr.ID <= 0 {
		w.Write(resp.Error("not found id"))
		return
	} else {
		err := rr.Update()
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}
	}

	w.Write(res.Marshal())
}

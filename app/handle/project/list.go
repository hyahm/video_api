package project

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/xmux"
)

func List(w http.ResponseWriter, r *http.Request) {
	// 如果是管理员的话， 权限里面不能显示管理员权限
	uid := xmux.GetInstance(r).Get("uid").(int64)
	rr := &resp.Response{}
	all, err := model.GetAllProject(uid)
	if err != nil {
		w.Write(resp.ErrorE(err))
		return
	}
	rr.Data = all
	w.Write(rr.Marshal())
}

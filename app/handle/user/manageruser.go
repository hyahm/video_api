package user

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func ManagerUsers(w http.ResponseWriter, r *http.Request) {
	uid := xmux.GetInstance(r).Get("uid").(int64)
	// 首先必须要是普通管理员
	kns, err := model.GetManagerUsersKeyName(uid)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	res := resp.Response{
		Data: kns,
	}
	w.Write(res.Marshal())
}

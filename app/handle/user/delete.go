package user

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func Delete(w http.ResponseWriter, r *http.Request) {
	// 用户登录
	id := xmux.Var(r)["id"]
	uid := xmux.GetInstance(r).Get("uid").(int64)
	err := model.DeleteUser(uid, id)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
	}
	w.Write(resp.Sucess())
}

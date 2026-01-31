package category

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
	err := model.Delete(id, uid)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write(resp.Sucess())
}

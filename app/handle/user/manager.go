package user

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func Managers(w http.ResponseWriter, r *http.Request) {
	uid := xmux.GetInstance(r).Get("uid").(int64)
	if uid != goconfig.ReadInt64("server.adminId", 1) {
		w.Write(resp.ErrorNoPermission())
		return
	}
	kns, err := model.GetManagerKeyName()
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

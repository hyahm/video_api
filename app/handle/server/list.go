package server

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/xmux"
)

func List(w http.ResponseWriter, r *http.Request) {
	uid := xmux.GetInstance(r).Get("uid").(int64)
	sis, err := model.GetAllServerInfos(uid)
	if err != nil {
		w.Write(resp.ErrorE(err))
		return
	}
	resp := &resp.Response{
		Data: sis,
	}
	w.Write(resp.Marshal())
}

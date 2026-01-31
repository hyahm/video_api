package project

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/xmux"
)

func Map(w http.ResponseWriter, r *http.Request) {
	resp := &resp.Response{}
	var err error
	uid := xmux.GetInstance(r).Get("uid").(int64)
	resp.Data, err = model.GetAllProjectMap(uid)
	if err != nil {
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write(resp.Marshal())
}

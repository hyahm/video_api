package server

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/xmux"
)

func Update(w http.ResponseWriter, r *http.Request) {
	// uid := xmux.GetInstance(r).Get("uid").(int64)
	si := xmux.GetInstance(r).Data.(*model.ServerInfo)
	res := &resp.Response{}
	err := si.Update()
	if err != nil {
		w.Write(resp.ErrorE(err))
		return
	}
	res.ID = si.ID
	w.Write(res.Marshal())
}

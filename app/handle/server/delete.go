package server

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func Delete(w http.ResponseWriter, r *http.Request) {
	id := xmux.Var(r)["id"]
	si := model.ServerInfo{}
	err := si.Delete(id)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write(resp.Sucess())
}

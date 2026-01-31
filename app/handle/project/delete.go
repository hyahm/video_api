package project

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/xmux"
)

func Delete(w http.ResponseWriter, r *http.Request) {
	uid := xmux.GetInstance(r).Get("uid").(int64)
	id := r.FormValue("id")
	err := model.DeleteProject(uid, id)
	if err != nil {
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write(resp.Sucess())
}

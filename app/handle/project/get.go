package project

import (
	"api/model"
	"api/resp"
	"database/sql"
	"net/http"

	"github.com/hyahm/xmux"
)

func Get(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	project, err := model.GetProjectById(id)
	if err != nil {
		w.Write(resp.ErrorE(err))
		return
	}
	res := resp.Response{
		Data: project,
	}
	w.Write(res.Marshal())
}

func GetDir(w http.ResponseWriter, r *http.Request) {
	id := xmux.Var(r)["id"]
	res := resp.Response{}
	_, dir, err := model.GetProjectDirById(id)
	if err != nil {
		if err == sql.ErrNoRows {
			w.Write(res.Marshal())
			return

		}
		w.Write(resp.ErrorE(err))
		return
	}
	res.Data = dir

	w.Write(res.Marshal())
}

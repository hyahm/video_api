package project

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func Update(w http.ResponseWriter, r *http.Request) {
	project := xmux.GetInstance(r).Data.(*model.Project)
	err := project.Update()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write(resp.Sucess())
}

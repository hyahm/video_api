package project

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func Create(w http.ResponseWriter, r *http.Request) {
	// manager 权限最多只能有一个
	project := xmux.GetInstance(r).Data.(*model.Project)
	uid := xmux.GetInstance(r).Get("uid").(int64)
	project.Uid = uid
	err := project.Create()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	resp := resp.Response{
		ID: project.ID,
	}

	w.Write(resp.Marshal())
}

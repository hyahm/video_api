package postparam

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func Get(w http.ResponseWriter, r *http.Request) {
	id := xmux.Var(r)["id"]
	post := &model.Postparam{}
	err := post.GetOne(id)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	res := &resp.Response{
		Data: post,
	}
	w.Write(res.Marshal())
}

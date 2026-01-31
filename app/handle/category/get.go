package category

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/xmux"
)

func Get(w http.ResponseWriter, r *http.Request) {
	// 用户登录
	id := xmux.Var(r)["id"]
	uid := xmux.GetInstance(r).Get("uid").(int64)
	resp := &resp.Response{}
	var err error
	resp.Data, err = model.GetCategoryById(id, uid)
	if err != nil {
		resp.Msg = err.Error()
		resp.Code = 1
	}

	w.Write(resp.Marshal())
}

package subcategory

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func SubCategoryList(w http.ResponseWriter, r *http.Request) {
	// 用户登录
	resp := &resp.Response{}
	var err error
	cid := xmux.Var(r)["cid"]
	resp.Data, err = model.GetAllSubCategoryByCategory(cid)
	if err != nil {
		golog.Error(err)
		resp.Msg = err.Error()
		resp.Code = 1
	}

	w.Write(resp.Marshal())
}

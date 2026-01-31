package category

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/xmux"
)

func Create(w http.ResponseWriter, r *http.Request) {
	category := xmux.GetInstance(r).Data.(*model.Category)

	uid := xmux.GetInstance(r).Get("uid").(int64)
	category.Uid = uid
	// if uid != goconfig.ReadInt64("server.adminId", 1) {
	// 	var exsit bool
	// 	for _, v := range category.Uids {
	// 		if v == uid {
	// 			exsit = true
	// 		}
	// 	}
	// 	if !exsit {
	// 		category.Uids = append(category.Uids, uid)
	// 	}
	// }

	err := category.Add()
	if err != nil {
		w.Write(resp.ErrorE(err))
		return
	}
	res := resp.Response{
		ID: category.Id,
	}
	w.Write(res.Marshal())
}

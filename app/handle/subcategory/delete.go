package subcategory

import (
	"api/model"
	"api/resp"
	"net/http"
	"strconv"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

type RequestDeleteSubCategory []int64

func SubCategoryDelete(w http.ResponseWriter, r *http.Request) {
	// 修改subcategory
	// 根据id删除
	// rds := *xmux.GetInstance(r).Data.(*RequestDeleteSubCategory)
	// err := model.DeleteSubCategory(rds...)
	// if err != nil {
	// 	w.Write(resp.ErrorE(err))
	// 	return
	// }
	w.Write(resp.Sucess())
	return
}

func Delete(w http.ResponseWriter, r *http.Request) {
	// 修改subcategory
	// 根据id删除
	id := xmux.Var(r)["id"]
	id64, _ := strconv.ParseInt(id, 10, 64)
	cid := xmux.Var(r)["cid"]
	uid := xmux.GetInstance(r).Get("uid").(int64)
	err := model.DeleteSubCategory(cid, id64, uid)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write(resp.Sucess())
}

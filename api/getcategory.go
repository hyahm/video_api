package api

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

type RequestCate struct {
	Category    string `json:"category"`
	SubCategory string `json:"subcategory"`
	User        string `json:"user"`
}

// 根据 大分类， 小分类判断是否存在， 应该还少了东西才对
func GetCategory(w http.ResponseWriter, r *http.Request) {
	// 获取所有分类
	rc := xmux.GetInstance(r).Data.(*RequestCate)
	uid, err := model.GetUserIdByUsername(rc.User)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	err = model.ExsitsByCategoryAndSubCategory(rc.Category, rc.SubCategory, uid)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write(resp.Sucess())
}

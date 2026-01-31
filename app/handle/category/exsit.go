package category

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

type RequestCategoryIsExsits struct {
	Category    string `json:"category"`
	SubCategory string `json:"subcategory"` // 子分类可能有多个， 逗号分隔
}

func CategoryIsExsit(w http.ResponseWriter, r *http.Request) {
	// 用户登录
	rcie := xmux.GetInstance(r).Data.(*RequestCategoryIsExsits)
	_, _, err := model.GetCidAndSubIdByCategoryAndSubCategory(rcie.Category, rcie.SubCategory)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write(resp.Sucess())
}

package subcategory

import (
	"api/model"
	"net/http"
)

type RequestUpdateSubCategory []*model.SubCategory

func SubCategoryUpdate(w http.ResponseWriter, r *http.Request) {
	// 修改subcaegory
	// a := xmux.GetInstance(r).Data.(*RequestUpdateSubCategory)
}

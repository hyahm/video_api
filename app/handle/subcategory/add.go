package subcategory

import (
	"api/model"
	"api/resp"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

type RequestAddSubCategory []string

type ResponseAddSubCategory struct {
	SubCategorys []*model.SubCategory `json:"subcategorys"`
	Code         int                  `json:"code"`
	Msg          string               `json:"msg,omitempty"`
}

func NewResponseAddSubCategory() *ResponseAddSubCategory {
	return &ResponseAddSubCategory{
		SubCategorys: make([]*model.SubCategory, 0),
	}
}

func (resp *ResponseAddSubCategory) Error(msg string) []byte {
	resp.Msg = msg
	resp.Code = 1
	return resp.Success()
}

func (resp *ResponseAddSubCategory) Success() []byte {
	send, err := json.Marshal(resp)
	if err != nil {
		golog.Error()
	}
	return send
}

func SubCategoryAdd(w http.ResponseWriter, r *http.Request) {
	// 修改subcaegory
	cidStr := xmux.Var(r)["cid"]

	resp := NewResponseAddSubCategory()

	cid, err := strconv.ParseInt(cidStr, 10, 64)
	if err != nil {
		w.Write(resp.Error(err.Error()))
		return
	}
	subCategoryNames := *xmux.GetInstance(r).Data.(*RequestAddSubCategory)
	for _, name := range subCategoryNames {
		subcate, err := model.InsertSubCategory(cid, strings.Trim(name, " "))
		if err != nil {
			golog.Error(err)
			continue
		}
		resp.SubCategorys = append(resp.SubCategorys, subcate)
	}
	w.Write(resp.Success())
}

type RequestCategory struct {
	Names []string `json:"names"`
	Cid   int64    `json:"cid"`
}

func Add(w http.ResponseWriter, r *http.Request) {
	// 修改subcaegory
	rc := xmux.GetInstance(r).Data.(*RequestCategory)
	uid := xmux.GetInstance(r).Get("uid").(int64)
	// 将names 添加到 分类中
	for i := range rc.Names {
		rc.Names[i] = strings.Trim(rc.Names[i], " ")
	}
	err := model.AddNamesToSucategory(rc.Names)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	err = model.UpdateSubcategory(rc.Cid, uid, rc.Names)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write(resp.Sucess())
}

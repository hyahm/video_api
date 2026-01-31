package category

import (
	"api/model"
	"api/resp"
	"encoding/json"
	"net/http"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

type AllCategory struct {
	Id          int64                `json:"id"`
	English     string               `json:"english"` // 分类英文名， 文件夹命名 唯一索引
	Name        string               `json:"name"`
	SubCategory []*model.SubCategory `json:"subcategorylist"`
}

type RespList struct {
	CategoryList []*AllCategory `json:"categorylist"`
	Code         int            `json:"code"`
	Msg          string         `json:"msg,omitempty"`
}

func CategorySubCategoryList(w http.ResponseWriter, r *http.Request) {
	// 用户登录
	resp := &RespList{
		CategoryList: make([]*AllCategory, 0),
	}
	uid := xmux.GetInstance(r).Get("uid").(int64)
	categorylist, err := model.GetAllCategoryList(uid)
	if err != nil {
		resp.Msg = err.Error()
		resp.Code = 1
	} else {
		for _, category := range categorylist {
			ac := &AllCategory{
				Id:      category.Id,
				English: category.English,
				Name:    category.Name,
			}
			var err error
			ac.SubCategory, err = model.GetAllSubCategoryByCategory(category.Id)
			if err != nil {
				golog.Error(err)
				continue
			}
			resp.CategoryList = append(resp.CategoryList, ac)
		}

	}

	send, err := json.Marshal(resp)
	if err != nil {
		golog.Error(err)
	}
	w.Write(send)
}

func List(w http.ResponseWriter, r *http.Request) {
	// 用户登录
	resp := &resp.Response{}
	var err error
	uid := xmux.GetInstance(r).Get("uid").(int64)
	resp.Data, err = model.GetAllCategoryList(uid)
	if err != nil {
		resp.Msg = err.Error()
		resp.Code = 1
	}

	w.Write(resp.Marshal())
}

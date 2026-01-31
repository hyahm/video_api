package home

import (
	"api/model"
	"api/resp"
	"encoding/json"
	"net/http"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

type ResposetHome struct {
	List  []*model.SimpleInfo `json:"list"`
	Code  int                 `json:"code"`
	Page  int                 `json:"page"`
	Total int                 `json:"total"`
	Msg   string              `json:"msg,omitempty"`
}

func (resh *ResposetHome) Mashal() []byte {
	send, err := json.Marshal(resh)
	if err != nil {
		golog.Error(err)
	}
	return send
}

type RequesttHome struct {
	English string `json:"english"`
	Page    int    `json:"page"`
	Limit   int    `json:"limit"`
}

func (reqh *RequesttHome) getList() (*ResposetHome, error) {
	// 通过类型获取相对应的值
	resh := &ResposetHome{
		List: make([]*model.SimpleInfo, 0),
	}

	count, err := model.GetCountByVideoCategory(reqh.English)
	if err != nil {
		golog.Error(err)
		return resh, err
	}
	// 根据页码和一页的条数获取
	page, start, end := xmux.GetLimit(count, reqh.Page, reqh.Limit)
	resh.Page = page
	resh.Total = count
	resh.List, err = model.GetSimpleByEnglishStartEnd(reqh.English, start, end)
	if err != nil {
		golog.Error(err)
		return resh, err
	}
	return resh, nil
}
func HomeList(w http.ResponseWriter, r *http.Request) {
	// 用户登录
	req := xmux.GetInstance(r).Data.(*RequesttHome)
	res, err := req.getList()
	if err != nil {
		resp.ErrorE(err)
		return
	}
	w.Write(res.Mashal())
}

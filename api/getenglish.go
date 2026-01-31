package api

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

type RequestCateName struct {
	Name string `json:"name"`
}

type ResponseEnglish struct {
	Code    int    `json:"code"`
	Msg     string `json:"msg,omitempty"`
	English string `json:"english"`
}

func GetEnglishByName(w http.ResponseWriter, r *http.Request) {
	rc := xmux.GetInstance(r).Data.(*RequestCateName)
	c := &model.Category{
		Name: rc.Name,
	}
	err := c.GetEnglish()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	res := &resp.Response{
		Data: c.English,
	}
	w.Write(res.Marshal())
}

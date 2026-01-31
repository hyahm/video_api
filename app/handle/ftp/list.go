package ftp

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/golog"
)

func List(w http.ResponseWriter, r *http.Request) {

	ftps, err := model.GetAllFtps()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	res := &resp.Response{
		Data: ftps,
	}
	w.Write(res.Marshal())
}

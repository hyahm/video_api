package ftp

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func Get(w http.ResponseWriter, r *http.Request) {
	id := xmux.Var(r)["id"]
	ftp := &model.FtpServer{}
	err := ftp.GetFtpById(id)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	res := &resp.Response{
		Data: ftp,
	}
	w.Write(res.Marshal())
}

package ftp

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func Save(w http.ResponseWriter, r *http.Request) {

	uid := xmux.GetInstance(r).Get("uid").(int64)
	if uid != goconfig.ReadInt64("server.admin.Id", 1) {
		golog.Error("no permision")
		w.Write(resp.Error("no permision"))
		return
	}
	ftp := xmux.GetInstance(r).Data.(*model.FtpServer)
	err := ftp.Save()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	res := &resp.Response{
		ID: ftp.ID,
	}
	w.Write(res.Marshal())
}

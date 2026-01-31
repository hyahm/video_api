package api

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

type RequestFtpUser struct {
	FtpUser string `json:"ftp_user"`
}

// 通过ftpuser 来获取 所属的用户
func GetUser(w http.ResponseWriter, r *http.Request) {
	rfu := xmux.GetInstance(r).Data.(*RequestFtpUser)
	user, err := model.GetUserByFtpUser(rfu.FtpUser)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	res := resp.Response{
		UserName: user,
	}
	w.Write(res.Marshal())
}

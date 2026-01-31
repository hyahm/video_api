package user

import (
	"api/model"
	"api/resp"
	"net/http"
	"strconv"

	"github.com/hyahm/xmux"
)

func Get(w http.ResponseWriter, r *http.Request) {
	// 能进来的不是管理员就是超级管理员
	id := xmux.Var(r)["id"]
	id64, _ := strconv.ParseInt(id, 10, 64)
	user := &model.User{
		ID: id64,
	}
	err := user.GetUserById()
	if err != nil {
		w.Write(resp.ErrorE(err))
		return
	}
	user.PwdView = ""
	user.IV = ""
	user.KeyUrl = ""
	user.Token = ""
	user.Password = ""
	user.Code = ""
	user.FtpId = 0

	res := &resp.Response{
		Data: user,
	}
	w.Write(res.Marshal())
}

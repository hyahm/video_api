package user

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func FtpUserList(w http.ResponseWriter, r *http.Request) {
	uid := xmux.GetInstance(r).Get("uid").(int64)
	ftpUsers, err := model.GetAllFtpUsers(uid)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	ru := &resp.Response{
		Data: ftpUsers,
	}

	w.Write(ru.Marshal())
}

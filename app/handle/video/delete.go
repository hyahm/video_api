package video

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

type RequestDelete struct {
	VID int64 `json:"vid"`
	PID int64 `json:"pid"`
}

func Delete(w http.ResponseWriter, r *http.Request) {
	// 删除自己的， 并且status != 2
	id := r.FormValue("id")
	uid := xmux.GetInstance(r).Get("uid").(int64)
	err := model.DeleteVideo(uid, id)
	if err != nil {
		golog.Error(err)
		w.Write(resp.Error("无法删除"))
		return
	}
	w.Write(resp.Sucess())
}

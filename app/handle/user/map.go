package user

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func Map(w http.ResponseWriter, r *http.Request) {
	uid := xmux.GetInstance(r).Get("uid").(int64)
	kns, err := model.GetUserKeyName(uid)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	res := resp.Response{
		Data: kns,
	}
	w.Write(res.Marshal())
}

func PublishUserMap(w http.ResponseWriter, r *http.Request) {
	uid := xmux.GetInstance(r).Get("uid").(int64)
	var kns []model.KeyName
	var err error
	kns, err = model.GetPublishUserKeyName(uid)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}

	res := resp.Response{
		Data: kns,
	}
	w.Write(res.Marshal())
}

package server

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/xmux"
)

type ResponseManagerId struct {
	Id int64 `json:"id"`
}

func GetManagerId(w http.ResponseWriter, r *http.Request) {
	res := &resp.Response{}
	uid := xmux.GetInstance(r).Get("uid").(int64)
	if uid != goconfig.ReadInt64("server.adminId", 1) {
		res.Data = make([]string, 0)
		w.Write(res.Marshal())
		return
	}
	kms, err := model.GetManagerKeyName()
	if err != nil {
		w.Write(resp.ErrorE(err))
		return
	}
	res.Data = kms
	w.Write(res.Marshal())
}

type RequestSetManager struct {
	Uid      int64 `json:"uid"`
	CreateId int64 `json:"create_id"`
}

func SetManagerId(w http.ResponseWriter, r *http.Request) {
	rsm := xmux.GetInstance(r).Data.(*RequestSetManager)

	uid := xmux.GetInstance(r).Get("uid").(int64)
	if uid != goconfig.ReadInt64("server.adminId", 1) {
		w.Write(resp.ErrorNoPermission())
		return
	}
	err := model.SetManagerId(rsm.Uid, rsm.CreateId)
	if err != nil {
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write(resp.Sucess())
}

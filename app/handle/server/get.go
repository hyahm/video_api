package server

import (
	"api/model"
	"api/resp"
	"encoding/json"
	"net/http"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

type ResponseServerInfo struct {
	ServerInfo *model.ServerInfo `json:"serverinfo"`
	Msg        string            `json:"msg,omitempty"`
	Code       int               `json:"code"`
}

func (rs *ResponseServerInfo) Error(msg string) []byte {
	rs.Msg = msg
	rs.Code = 1
	return rs.Marshal()
}

func (rs *ResponseServerInfo) Marshal() []byte {
	send, err := json.Marshal(rs)
	if err != nil {
		golog.Error(err)
	}
	return send
}

func GetServerInfo(w http.ResponseWriter, r *http.Request) {
	rs := &resp.Response{}
	var err error
	uid := xmux.GetInstance(r).Get("uid").(int64)
	rs.Data, err = model.NewServerInfo(xmux.Var(r)["id"], uid)
	if err != nil {
		w.Write(rs.Error(err.Error()))
		return
	}
	w.Write(rs.Marshal())
}

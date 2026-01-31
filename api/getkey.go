package api

import (
	"api/model"
	"api/resp"
	"encoding/json"
	"net/http"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

type RequestKey struct {
	User string `json:"user"`
}

type ResponseKey struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data *model.User `json:"data,omitempty"`
}

func GetKey(w http.ResponseWriter, r *http.Request) {
	rk := xmux.GetInstance(r).Data.(*RequestKey)
	responseKey := &ResponseKey{
		Data: &model.User{},
	}
	err := responseKey.Data.GetUserByUsername(rk.User)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	// "https://key.hugocut.com/json/key/20200907/22177.text"
	// json/key/20210524/33305.text
	responseKey.Data.KeyUrl = goconfig.ReadString("key.domain", "https://key.hugocut.com/") + responseKey.Data.KeyUrl

	send, err := json.Marshal(responseKey)
	if err != nil {
		golog.Error(err)
	}
	w.Write(send)
}

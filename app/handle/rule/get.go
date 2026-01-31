package rule

import (
	"api/model"
	"api/resp"
	"encoding/json"
	"net/http"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

type ResponseRule struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

func GetRule(w http.ResponseWriter, r *http.Request) {

	rr := &ResponseRule{}
	id := xmux.Var(r)["id"]
	rules, err := model.GetRuleById(id)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	rr.Data = rules
	send, err := json.Marshal(rr)
	if err != nil {
		golog.Error(err)
	}
	w.Write(send)
}

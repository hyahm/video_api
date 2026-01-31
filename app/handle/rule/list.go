package rule

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func List(w http.ResponseWriter, r *http.Request) {
	rr := &resp.Response{}
	uid := xmux.GetInstance(r).Get("uid").(int64)
	if uid == goconfig.ReadInt64("adminId", 1) {
		rules, err := model.GetAllRule()
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}
		rr.Data = rules
	} else {
		rules, err := model.GetMyRules(uid)
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}
		rr.Data = rules
	}

	w.Write(rr.Marshal())
}

func Copy(w http.ResponseWriter, r *http.Request) {
	rule := xmux.GetInstance(r).Data.(*model.NewRule)
	uid := xmux.GetInstance(r).Get("uid").(int64)
	rr := &resp.Response{}
	err := rule.Copy(uid)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	rr.ID = rule.ID
	w.Write(rr.Marshal())
}

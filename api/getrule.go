package api

import (
	"api/model"
	"api/resp"
	"encoding/json"
	"net/http"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

type RequestRule struct {
	User     string `json:"user"`
	RuleName string `json:"rulename"`
	RuleType int    `json:"rule_type"`
}

type ResponseRule struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Rule *model.Rule `json:"data"`
}

func GetRule(w http.ResponseWriter, r *http.Request) {
	rr := xmux.GetInstance(r).Data.(*RequestRule)
	// 获取uid
	uid, err := model.GetUserIdByUsername(rr.User)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	//
	rule, err := model.GetRuleByUidAndTitle(uid, rr.RuleName)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	respRule := &ResponseRule{
		Rule: rule,
	}
	b, err := json.Marshal(respRule)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write(b)
}

func GetRuleByUserAndName(w http.ResponseWriter, r *http.Request) {
	resprule := xmux.GetInstance(r).Data.(*RequestRule)
	rr := &resp.Response{}
	rules, err := model.GetRuleByUserAndName(resprule.User, resprule.RuleName, resprule.RuleType)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	if rules.ID <= 0 {
		golog.Error("此用户找不到规则" + resprule.RuleName)
		w.Write(resp.Error("此用户找不到规则" + resprule.RuleName))
		return
	}
	rr.Data = rules.Value
	send, err := json.Marshal(rr)
	if err != nil {
		golog.Error(err)
	}
	w.Write(send)
}

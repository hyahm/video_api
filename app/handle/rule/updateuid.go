package rule

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

type ChangeRuleOwner struct {
	Uid    int64 `json:"uid"`
	RuleID int64 `json:"rule_id"`
}

func UpdateUid(w http.ResponseWriter, r *http.Request) {
	cro := xmux.GetInstance(r).Data.(*ChangeRuleOwner)
	uid := xmux.GetInstance(r).Get("uid").(int64)
	err := model.UpdateRuleCreateId(cro.RuleID, cro.Uid, uid)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write(resp.Sucess())
}

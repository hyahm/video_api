package route

import (
	"api/app/handle/rule"
	"api/model"

	"github.com/hyahm/xmux"
)

// 规则页面
func RuleRouter() *xmux.RouteGroup {
	ruleRouter := xmux.NewRouteGroup()
	// 创建规则页面
	ruleRouter.Post("/rule/create", rule.Create).BindJson(model.NewRule{})

	// 规则列表页面
	ruleRouter.Post("/rule/list", rule.List)
	ruleRouter.Post("/rule/copy", rule.Copy).BindJson(model.NewRule{})
	ruleRouter.Post("/rule/{int:id}", rule.GetRule)
	ruleRouter.Post("/rule/delete/{int:id}", rule.Delete)
	ruleRouter.Post("/rule/update/owner", rule.UpdateUid).BindJson(rule.ChangeRuleOwner{})
	return ruleRouter
}

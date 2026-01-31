package pool

import (
	"api/model"
	"api/pkg"
	"api/queue"
	"api/resp"
	"bytes"
	"encoding/json"
	"io"
	"net/http"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func Send(w http.ResponseWriter, r *http.Request) {
	pd := xmux.GetInstance(r).Data.(*pkg.PoolStruct)
	uid := xmux.GetInstance(r).Get("uid").(int64)
	if uid != goconfig.ReadInt64("server.adminId", 1) {
		w.Write(resp.Error("没有权限"))
		return
	}
	err := queue.AddPool(pd)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write(resp.Sucess())
}

type Video struct {
	Identifier string           `json:"identifier"`
	Name       string           `json:"name"`
	User       string           `json:"user"`
	Category   string           `json:"category"`
	Comefrom   int              `json:"comefrom"`
	Rule       string           `json:"rule"`
	Filename   string           `json:"filename"`
	Video      model.Title      `json:"video"`
	Postparam  *model.Postparam `json:"postparam"`
	Image      model.Title      `json:"image"`
	IsUpload   bool             `json:"isupload"`
	OverWrite  bool             `json:"overwrite"`
}

func ReSend(w http.ResponseWriter, r *http.Request) {
	id := xmux.Var(r)["id"]
	uid := xmux.GetInstance(r).Get("uid").(int64)
	// 查询到对应的数据
	video := &model.Video{}
	err := video.GetVideoById(id)
	if err != nil {
		golog.Error(err)
		w.Write(resp.Error("找不到对应的值"))
		return
	}

	// 判断uid
	if uid != goconfig.ReadInt64("server.adminId", 1) && uid != video.UID {
		golog.Error(err)
		w.Write(resp.Error("没有权限"))
		return
	}
	username, err := model.GetUsernameById(video.UID)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	rulename, err := model.GetRuleNameByID(video.RuleId)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	var subcategory string
	if len(video.SubcategoryIds) > 0 {
		subcategory, err = model.GetSubCategoryNames(video.SubcategoryIds)
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}
	} else {
		w.Write(resp.Error("subcate不能为空"))
		return
	}
	categoryname, _, err := model.GetCategoryNameAndEnglishById(video.CategoryId)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	// 查看是否在处理

	p := &Video{
		Identifier: video.Identifier,
		User:       username,
		Rule:       rulename,
		Comefrom:   video.Comefrom,
		Filename:   video.Filename,
		Video: model.Title{
			Title:    video.Title,
			Cat:      categoryname,
			Subcat:   subcategory,
			Actor:    video.Actor,
			Uploader: video.Uploader,
		},
		Postparam: &model.Postparam{},
		IsUpload:  video.IsUpload,
		OverWrite: video.OverWrite,
	}
	// 插入发送对应规则的api
	api, err := model.GetRuleApiByID(video.RuleId)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	err = p.Postparam.GetOne(video.PostId)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	sendData, _ := json.Marshal(p)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	res, err := http.Post(api, "application/json", bytes.NewReader(sendData))
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write(b)
}

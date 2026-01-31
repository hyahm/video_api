package video

import (
	"api/model"
	"api/pkg"
	"api/queue"
	"api/resp"
	"net/http"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

type RequestPublish struct {
	CatId     int64   `json:"cat_id"`     // 大分类
	SubcateId []int64 `json:"subcate_id"` // 子分类
	Rule_id   int64   `json:"rule_id"`    // 规则
	Id        int64   `json:"id"`         // 视频id
	Title     string  `json:"title"`      // 视频标题
	ProjectId int64   `json:"project_id"`
}

// 重新发布给第三方
func Publish(w http.ResponseWriter, r *http.Request) {
	rp := xmux.GetInstance(r).Data.(*RequestPublish)
	uid := xmux.GetInstance(r).Get("uid").(int64)
	video := &model.Video{}
	err := video.GetVideoById(rp.Id)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}

	username, err := model.GetUsernameById(uid)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}

	owner, err := model.GetUsernameById(video.OwnerID)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	rulename, err := model.GetRuleNameByID(rp.Rule_id)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}

	subcate, err := model.GetSubcateStringByIss(rp.SubcateId)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}

	cate, _, err := model.GetCategoryNameAndEnglishById(rp.CatId)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	resource, err := model.GetResourceById(video.ResourceID)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	_, project, err := model.GetProjectDirById(video.ProjectId)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	ps := &pkg.PoolStruct{
		Identifier: video.Identifier,
		Name:       video.Name,
		User:       username,
		Rule:       rulename,
		Filename:   video.Filename,
		Video: model.Title{
			Cat:      cate,
			Title:    rp.Title,
			Subcat:   subcate,
			Actor:    video.Actor,
			Uploader: video.Uploader,
		},
		Owner:     owner,
		Coin:      video.Coin,
		ProjectID: rp.ProjectId,
		Project:   project,
		Resource:  resource,
		Size:      video.Size,
	}
	// 添加到pool
	err = queue.AddPool(ps)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write(resp.Sucess())
}

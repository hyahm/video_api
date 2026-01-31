package pool

import (
	"api/model"
	"api/pkg"
	"api/queue"
	"api/resp"
	"database/sql"
	"net/http"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func ReCut(w http.ResponseWriter, r *http.Request) {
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
	if uid != goconfig.ReadInt64("server.adminId", 1) {
		if uid != video.UID || video.CutTimes < 1 {
			w.Write(resp.Error("没有权限"))
			return
		}
	}

	username, err := model.GetUsernameById(video.UID)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	owner, err := model.GetUsernameById(video.OwnerID)
	if err != nil {
		if err == sql.ErrNoRows {
			owner = username
		} else {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}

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

	categoryname, categoryenglish, err := model.GetCategoryNameAndEnglishById(video.CategoryId)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	// 查看是否在处理
	rs, err := model.GetDefaltResource()
	if err != nil {
		golog.Error(err)
		w.Write(resp.Error("找不到配置，请查看数据库"))
		return
	}

	_, projectDir, err := model.GetProjectDirById(video.ProjectId)
	if err != nil {
		golog.Error(err)
		w.Write(resp.Error("找不到配置，请查看数据库"))
		return
	}
	p := &pkg.PoolStruct{
		Category:   categoryenglish,
		Identifier: video.Identifier,
		Name:       video.Name,
		User:       username,
		Owner:      owner,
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
		OverWrite: video.OverWrite,
		UploadUid: video.UploadUID,
		IsUpload:  video.IsUpload,
		Resource:  rs,
		Project:   projectDir,
		ProjectID: video.ProjectId,
		Coin:      video.Coin,
		Size:      video.Size,
	}
	// 插入到 pool 中
	err = queue.AddPool(p)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write(resp.Sucess())
}

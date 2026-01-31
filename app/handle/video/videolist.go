package video

import (
	"api/app/handle"
	"api/model"
	"api/resp"
	"encoding/json"
	"net/http"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func VideoList(w http.ResponseWriter, r *http.Request) {
	search := xmux.GetInstance(r).Data.(*handle.Search)
	if search.OrderBy == "" {
		search.OrderBy = "id"
	}
	uid := xmux.GetInstance(r).Get("uid").(int64)
	var projectIds []int64
	var err error
	// 判断 uid 是否有spider 权限
	if uid != goconfig.ReadInt64("server.adminId", 1) {
		projectIds, err = model.GetMyProjectIdByUid(uid)
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}
	}
	where, args := search.MakeVideoWhere(projectIds)
	as := model.GetVideoList(search.Limit, search.Page, where, search.OrderBy, args)
	send, err := json.Marshal(as)
	if err != nil {
		golog.Error(err)
	}
	w.Write(send)
}

func PoolList(w http.ResponseWriter, r *http.Request) {
	search := xmux.GetInstance(r).Data.(*handle.Search)
	if search.OrderBy == "" {
		search.OrderBy = "id"
	}
	where, args := search.MakePoolWhere()
	as := model.GetVideoList(search.Limit, search.Page, where, search.OrderBy, args)
	send, err := json.Marshal(as)
	if err != nil {
		golog.Error(err)
	}
	w.Write(send)
}

func SpiderList(w http.ResponseWriter, r *http.Request) {
	search := xmux.GetInstance(r).Data.(*handle.Search)
	if search.OrderBy == "" {
		search.OrderBy = "id"
	}
	uid := xmux.GetInstance(r).Get("uid").(int64)
	var projectIds []int64
	var err error
	// 判断 uid 是否有spider 权限
	if uid != goconfig.ReadInt64("server.adminId", 1) {
		// isSpiderUser, err := model.IsSpiderRoleUser(uid)
		// if err != nil {
		// 	if err == sql.ErrNoRows {
		// 		w.Write(resp.Sucess())
		// 		return
		// 	}
		// 	golog.Error(err)
		// 	w.Write(resp.ErrorE(err))
		// 	return
		// }
		// if !isSpiderUser {
		// 	golog.Error("no permission")
		// 	w.Write(resp.Error("no permission"))
		// 	return
		// }
		// 获取所属项目的所有用户上传的文件
		projectIds, err = model.GetMyProjectIdByUid(uid)
		// select uids from project where json_contains(uids, json_array(?))  // 拿到所有的所属用户
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}
	}

	where, args := search.MakeSpiderVideoWhere(projectIds)

	as := model.GetVideoList(search.Limit, search.Page, where, search.OrderBy, args)
	send, err := json.Marshal(as)
	if err != nil {
		golog.Error(err)
	}
	w.Write(send)
}

func UploadList(w http.ResponseWriter, r *http.Request) {
	search := xmux.GetInstance(r).Data.(*handle.Search)
	uid := xmux.GetInstance(r).Get("uid").(int64)
	// 找到自己相关的项目
	uids := make([]int64, 0)
	var err error
	if uid != goconfig.ReadInt64("server.adminId", 1) {
		uids, err = model.GetMyProjectIdByUid(uid)
		// select uids from project where json_contains(uids, json_array(?))  // 拿到所有的所属用户
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}
	}
	where, args := search.MakeUploadVideoWhere(uids)
	as := model.GetAllUploads(search.Limit, search.Page, where, args)
	send, err := json.Marshal(as)
	if err != nil {
		golog.Error(err)
	}
	w.Write(send)
}

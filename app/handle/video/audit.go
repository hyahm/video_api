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

type RequestAudit struct {
	ID     int64 `json:"id"`
	Status int   `json:"status"`
}

func Audit(w http.ResponseWriter, r *http.Request) {
	// 删除自己的， 并且status != 2
	ra := xmux.GetInstance(r).Data.(*RequestAudit)
	video := &model.Video{}
	err := video.GetVideoById(ra.ID)
	if err != nil {
		golog.Error(err)
		w.Write(resp.Error("找不到对应的值"))
		return
	}
	resource, err := model.GetResourceById(video.ResourceID)
	if err != nil {
		golog.Error(err)
		w.Write(resp.Error("资源服务器没有配置对，请联系管理员"))
		return
	}
	if ra.Status == 1 {
		ps := &pkg.PoolStruct{
			Category:   "77_crawl",
			Identifier: video.Identifier,
			Name:       video.Name,
			User:       "yingzheng",
			Owner:      "shenhe",
			Rule:       "yingzheng",
			Comefrom:   video.Comefrom,
			Filename:   video.Filename,
			Video: model.Title{
				Title:    video.Title,
				Cat:      "77_crawl",
				Subcat:   "网红热点",
				Actor:    video.Actor,
				Uploader: video.Uploader,
			},
			IsUpload:  video.IsUpload,
			OverWrite: video.OverWrite,
			UploadUid: video.UploadUID,
			Resource:  resource,
		}
		// 插入到 pool 中
		err := queue.AddPool(ps)
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}
		video.Status = 2
	} else {
		video.Status = 4
	}
	err = video.UpdateStatus()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write(resp.Sucess())
}

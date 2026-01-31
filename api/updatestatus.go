package api

import (
	"api/model"
	"api/resp"
	"net/http"
	"time"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

type RequestUpdateStatus struct {
	Identifier string `json:"identifier"`
	Rule       string `json:"rule"`
	User       string `json:"user"`
	FileType   int    `json:"file_type"` // 0 : 视频  1: 图片
	// #  10: 等待资源  5: 处理失败   1: 处理中   2: 处理成功    1: 审核通过  4: 审核失败   3: 需要审核 ， 6 等待旋转
	Status    int    `json:"status"`
	Msg       string `json:"msg"`
	Size      int64  `json:"size"`
	ResouceID int64  `json:"resource_id"`
}

func UpdateStatus(w http.ResponseWriter, r *http.Request) {
	rus := xmux.GetInstance(r).Data.(*RequestUpdateStatus)
	videoLocker.Lock()
	defer videoLocker.Unlock()
	if rus.FileType == 0 {
		// 获取用户id
		video, err := model.ExsitVideo(rus.User, rus.Rule, rus.Identifier)
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}
		video.Msg = rus.Msg
		video.Status = rus.Status
		video.Size = rus.Size
		video.ResourceID = rus.ResouceID
		if video.ID > 0 {
			// 修改状态
			_, err = video.UpdateVideoStatus()
			if err != nil {
				golog.Error(err)
				w.Write(resp.ErrorE(err))
				return
			}
		} else {
			// 添加视频
			postparam := model.Postparam{}
			err = postparam.Insert()
			if err != nil {
				golog.Error(err)
				w.Write(resp.ErrorE(err))
				return
			}
			video.PostId = postparam.ID
			if video.Status == 0 {
				video.Status = 1
			}

			err = video.InsertStatus()
			if err != nil {
				golog.Error(err)
				w.Write(resp.ErrorE(err))
				return
			}
		}
		w.Write(resp.Sucess())
	} else {
		// 获取用户id
		image, err := model.ExsitImage(rus.User, rus.Rule, rus.Identifier)
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}
		image.Msg = rus.Msg
		image.Status = rus.Status

		if image.ID > 0 {
			// 修改状态
			image.UpdateTime = time.Now().Unix()
			err = image.Update()
			if err != nil {
				golog.Error(err)
				w.Write(resp.ErrorE(err))
				return
			}
		} else {
			// 添加视频
			image.Status = 1
			image.CreateTime = time.Now().Unix()
			err = image.Insert()
			if err != nil {
				golog.Error(err)
				w.Write(resp.ErrorE(err))
				return
			}
		}
		w.Write(resp.Sucess())
	}

}

package api

import (
	"api/model"
	"api/resp"
	"net/http"
	"sync"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

type Video struct {
	Title    string `json:"title"`
	Cat      string `json:"cat"`
	Subcate  string `json:"subcat"`
	Uploader string `json:"uploader"`
	Actor    string `json:"actor"`
}

type RequestVideo struct {
	Identifier string           `json:"identifier"`
	Name       string           `json:"name"`
	Category   string           `json:"category"`
	User       string           `json:"user"`
	Comefrom   int              `json:"comefrom"`
	Rule       string           `json:"rule"`
	Filename   string           `json:"filename"`
	Video      *Video           `json:"video"`
	Postparam  *model.Postparam `json:"postparam"`
	OverWrite  bool             `json:"overwrite"`
	Pool       bool             `json:"pool"`
	Dryrun     bool             `json:"dryrun"`
	IsUpload   bool             `json:"isupload"`
	Owner      string           `json:"owner"`
	UploadUid  int64            `json:"upload_uid"`
	IsSpider   bool             `json:"isspider"`
	Resource   model.Resource   `json:"resource"`
	ProjectId  int64            `json:"project_id"`
	Statue     int              `json:"status"`
	Msg        string           `json:"msg"`
	Coin       int              `json:"coin"`
	Shelves    bool             `json:"shelves"`
}

var videoLocker sync.Mutex

func init() {
	videoLocker = sync.Mutex{}
}

func SaveVideo(w http.ResponseWriter, r *http.Request) {
	rv := xmux.GetInstance(r).Data.(*RequestVideo)
	var CategoryId int64
	var SubcategoryIds []int64
	var err error
	if !rv.IsSpider {
		CategoryId, SubcategoryIds, err = model.GetCidAndSubIdByCategoryAndSubCategory(rv.Video.Cat, rv.Video.Subcate)
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}
	}
	videoLocker.Lock()
	defer videoLocker.Unlock()
	// 先判断是否存在， 如果存在就修改， 不存在就增加
	video, err := model.ExsitVideo(rv.User, rv.Rule, rv.Identifier)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	// 如果是爬虫的话， 不需要分类
	video.IsSpider = rv.IsSpider
	video.ResourceID = rv.Resource.ID
	video.CategoryId = CategoryId
	video.SubcategoryIds = SubcategoryIds
	video.OwnerID, _ = model.GetUserIdByUsername(rv.Owner)
	video.Actor = rv.Video.Actor
	video.Comefrom = rv.Comefrom
	video.Filename = rv.Filename
	video.Identifier = rv.Identifier
	video.IsUpload = rv.IsUpload
	video.ProjectId = rv.ProjectId
	video.Status = rv.Statue
	video.Name = rv.Name
	video.OverWrite = true
	video.Pool = rv.Pool
	video.UploadUID = rv.UploadUid
	video.Title = rv.Video.Title
	video.Uploader = rv.Video.Uploader
	video.Msg = rv.Msg
	video.Shelves = rv.Shelves
	video.Coin = rv.Coin
	// 存在并且允许修改就修改
	if video.ID > int64(0) {
		// 修改操作
		err = video.Update()
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}

		// 更新 postparam表
		rv.Postparam.ID = video.PostId
		if rv.Postparam.ID > 0 {
			err = rv.Postparam.Update()
			if err != nil {
				golog.Error(err)
				w.Write(resp.ErrorE(err))
				return
			}
		} else {
			err = rv.Postparam.Insert()
			if err != nil {
				golog.Error(err)
				w.Write(resp.ErrorE(err))
				return
			}
			// 更新post_id
			pid := model.Video{
				ID:     video.ID,
				PostId: rv.Postparam.ID}
			err = pid.Update()
			if err != nil {
				golog.Error(err)
				w.Write(resp.ErrorE(err))
				return
			}
		}

	} else {
		// 增加操作
		err = rv.Postparam.Insert()
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}
		video.PostId = rv.Postparam.ID
		err = video.Insert()
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}
	}
	if rv.Coin > 0 && !rv.IsSpider {
		user := model.User{
			Coin: -rv.Coin,
			ID:   video.UID,
		}
		err = user.Update()
		if err != nil {
			golog.Error("coin insert error: ", err)
		}
	}
	w.Write(resp.Sucess())
}

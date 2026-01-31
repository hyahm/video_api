package api

import (
	"api/model"
	"api/resp"
	"net/http"
	"time"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

type RequestImage struct {
	Identifier string           `json:"identifier"`
	Name       string           `json:"name"`
	Category   string           `json:"category"`
	User       string           `json:"user"`
	Comefrom   int              `json:"comefrom"`
	Rule       string           `json:"rule"`
	Filename   string           `json:"filename"`
	Image      *Video           `json:"image"`
	Postparam  *model.Postparam `json:"postparam"`
	OverWrite  bool             `json:"overwrite"`
	Pool       bool             `json:"pool"`
	Dryrun     bool             `json:"dryrun"`
	IsUpload   bool             `json:"isupload"`
	Owner      string           `json:"owner"`
	UploadUid  int64            `json:"upload_uid"`
	IsSpider   bool             `json:"isspider"`
}

func SaveImage(w http.ResponseWriter, r *http.Request) {
	rv := xmux.GetInstance(r).Data.(*RequestImage)

	// 先判断是否存在， 如果存在就修改， 不存在就增加
	image, err := model.ExsitImage(rv.User, rv.Rule, rv.Identifier)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}

	// 如果是爬虫的话， 不需要分类
	image.CategoryId, image.SubcategoryIds, err = model.GetCidAndSubIdByCategoryAndSubCategory(rv.Image.Cat, rv.Image.Subcate)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}

	image.Actor = rv.Image.Actor
	image.Filename = rv.Filename
	image.Identifier = rv.Identifier
	image.Name = rv.Name
	image.OverWrite = true
	image.URL = rv.Postparam.Cover
	image.ThumbSeries = rv.Postparam.ThumbSeries
	image.UploadUID = rv.UploadUid
	image.Title = rv.Image.Title
	image.Uploader = rv.Image.Uploader
	// 存在并且允许修改就修改
	if image.ID > int64(0) {
		// 修改操作
		image.UpdateTime = time.Now().Unix()
		err = image.Update()
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}

	} else {
		image.CreateTime = time.Now().Unix()
		image.Status = 1
		err = image.Insert()
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}
	}
	w.Write(resp.Sucess())
}

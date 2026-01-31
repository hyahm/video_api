package video

import (
	"api/model"
	"api/resp"
	"net/http"
	"time"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

type RequestJson struct {
	Identifier string  `json:"identifier"`
	Title      string  `json:"title"`
	Filename   string  `json:"filename"`
	CatId      int64   `json:"cat_id"`
	SubcateId  []int64 `json:"subcate_id"`
	Actor      string  `json:"actor"`
	RuleId     int64   `json:"rule_id"`
	OverWrite  bool    `json:"overwrite"`
}

func CreateJson(w http.ResponseWriter, r *http.Request) {
	rj := xmux.GetInstance(r).Data.(*RequestJson)
	uid := xmux.GetInstance(r).Get("uid").(int64)
	video := &model.Video{
		Identifier:     rj.Identifier,
		Title:          rj.Title,
		Filename:       rj.Filename,
		Actor:          rj.Actor,
		CategoryId:     rj.CatId,
		SubcategoryIds: rj.SubcateId,
		UID:            uid,
		RuleId:         rj.RuleId,
		CreateTime:     time.Now().Unix(),
		OverWrite:      rj.OverWrite,
		Status:         10,
		Msg:            "等待上传资源",
	}
	err := video.ExsitVideo()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	if video.ID > 0 {
		golog.Error("exsit video")
		w.Write(resp.Error("exsit video"))
		return
	}
	err = video.Insert()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write(resp.Sucess())
}

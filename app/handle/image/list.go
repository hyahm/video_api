package image

import (
	"api/app/handle"
	"api/model"
	"api/pkg"
	"api/resp"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func ImageList(w http.ResponseWriter, r *http.Request) {
	search := xmux.GetInstance(r).Data.(*handle.Search)
	uid := xmux.GetInstance(r).Get("uid").(int64)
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
	where, args := search.MakeImageWhere(uids)
	as := model.GetImageList(search.Limit, search.Page, where, args)
	send, err := json.Marshal(as)
	if err != nil {
		golog.Error(err)
	}
	w.Write(send)
}

func Download(w http.ResponseWriter, r *http.Request) {
	id := xmux.Var(r)["id"]
	// uid := xmux.GetInstance(r).Get("uid").(int64)
	image := model.Image{}
	err := image.GetImageById(id)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}

	rulename, err := model.GetRuleNameByID(image.RuleId)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	var subcategory string
	if len(image.SubcategoryIds) > 0 {
		subcategory, err = model.GetSubCategoryNames(image.SubcategoryIds)
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}
	}
	_, categoryenglish, err := model.GetCategoryNameAndEnglishById(image.CategoryId)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	// 查看是否在处理

	p := &pkg.UserImageStruct{
		Identifier: image.Identifier,
		Rule:       rulename,
		Image: model.Title{
			Title:    image.Title,
			Cat:      categoryenglish,
			Subcat:   subcategory,
			Actor:    image.Actor,
			Uploader: image.Uploader,
		},
		OverWrite: image.OverWrite,
	}
	// 插入到 pool 中
	send, err := json.Marshal(p)
	if err != nil {
		golog.Error(err)
	}
	w.Header().Add("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, p.Identifier+".json"))
	w.Header().Add("Content-Type", "text/plain")
	w.Write(send)
}

func Delete(w http.ResponseWriter, r *http.Request) {
	// 删除自己的， 并且status != 2
	id := r.FormValue("id")
	uid := xmux.GetInstance(r).Get("uid").(int64)
	err := model.DeleteImage(uid, id)
	if err != nil {
		golog.Error(err)
		w.Write(resp.Error("无法删除"))
		return
	}
	w.Write(resp.Sucess())
}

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

func Create(w http.ResponseWriter, r *http.Request) {
	rj := xmux.GetInstance(r).Data.(*RequestJson)
	uid := xmux.GetInstance(r).Get("uid").(int64)
	image := &model.Image{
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
	err := image.Exist()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}

	err = image.Insert()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write(resp.Sucess())
}

func Show(w http.ResponseWriter, r *http.Request) {
	filename := xmux.Var(r)["filename"]
	f, err := os.Open(filepath.Join(goconfig.ReadString("store.image", "image"), filename))
	if err != nil {
		w.WriteHeader(404)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "image/jpeg")
	io.Copy(w, f)
}

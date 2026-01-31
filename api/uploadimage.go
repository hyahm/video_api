package api

import (
	"api/model"
	"api/resp"
	"database/sql"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func UploadImage(w http.ResponseWriter, r *http.Request) {
	identifier := r.FormValue("identifier")
	title := r.FormValue("title")
	uid := xmux.GetInstance(r).Get("uid").(int64)
	actor := r.FormValue("actor")
	// 这三个都是 master 分类里面的
	rule := r.FormValue("rule")
	cat := r.FormValue("cat")
	subcat := r.FormValue("subcat")
	filename := r.FormValue("filename")
	image, _, err := r.FormFile("image")

	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	up := &model.Upload{
		Identifier: identifier,
		Title:      title,
		Actor:      actor,
		UserId:     uid,
		Typ:        1,
		FtpId:      goconfig.ReadInt64("server.ftp", 4),
		PlayDomain: goconfig.ReadWithEndSlash("server.domain", "http://127.0.0.1:9999/"),
	}

	up.Rule, up.Typ, err = model.GetRuleByRuleName(rule, uid)
	if err != nil {
		if err == sql.ErrNoRows {
			golog.Error("规则没找到: " + rule)
			w.Write(resp.Error("规则没找到: " + rule))
			return
		}
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	if up.Typ != 1 {
		w.Write(resp.Error("不是图片规则"))
		return
	}
	up.Subcate, err = model.GetSubcategoryIds(subcat)
	if err != nil {
		if err == sql.ErrNoRows {
			golog.Error(err)
			w.Write(resp.Error("子分类没找到: " + subcat))
			return
		}
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	if len(up.Subcate) == 0 {
		w.Write(resp.Error("缺少子分类， 或者子分类找不到"))
		return
	}
	up.Cat, err = model.GetCategoryId(cat, uid, up.Subcate)
	if err != nil {
		if err == sql.ErrNoRows {
			w.Write(resp.Error("用户 找不到对应的分类或子分类"))
		} else {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
		}

		return
	}

	f, err := os.OpenFile(filepath.Join(goconfig.ReadString("store.image", "image"), filename), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	defer f.Close()

	_, err = io.Copy(f, image)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}

	up.Created = time.Now().Unix()
	// 3 是未审核状态
	up.Status = 3
	// 清除key

	// pkg.ClearPart(key)
	// 清除临时文件夹

	// 入库

	err = up.Insert()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write(resp.Sucess())
}

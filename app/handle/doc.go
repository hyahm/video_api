package handle

import (
	"api/model"
	"api/resp"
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

func DocList(w http.ResponseWriter, r *http.Request) {
	uid := xmux.GetInstance(r).Get("uid").(int64)
	docs, err := model.GetAllDocs(uid)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	res := resp.Response{
		Data: docs,
	}
	w.Write(res.Marshal())
}

func DocSave(w http.ResponseWriter, r *http.Request) {
	uid := xmux.GetInstance(r).Get("uid").(int64)
	doc := xmux.GetInstance(r).Data.(*model.Doc)
	if uid != goconfig.ReadInt64("server.adminId", 1) {
		w.Write(resp.ErrorNoPermission())
		return
	}
	err := doc.Save()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	res := resp.Response{
		ID: doc.ID,
	}
	w.Write(res.Marshal())
}

func DocDelete(w http.ResponseWriter, r *http.Request) {
	uid := xmux.GetInstance(r).Get("uid").(int64)
	doc := xmux.GetInstance(r).Data.(*model.Doc)
	if uid != goconfig.ReadInt64("server.adminId", 1) {
		w.Write(resp.ErrorNoPermission())
		return
	}
	err := doc.Delete()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write(resp.Sucess())
}

func UploadImage(w http.ResponseWriter, r *http.Request) {
	fl, head, err := r.FormFile("image")
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	name := fmt.Sprintf("%d", time.Now().Unix())
	f, err := os.OpenFile(
		filepath.Join(goconfig.ReadString("store.image", "image"), name),
		os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	n, err := io.Copy(f, fl)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	if n != head.Size {
		golog.Error("error")
		w.Write(resp.Error("error"))
		return
	}
	res := resp.Response{
		Data: goconfig.ReadWithoutEndSlash("server.domain", "http://127.0.0.1:9999") + "/show/image/" + name,
	}

	w.Write(res.Marshal())
}

func ShowImage(w http.ResponseWriter, r *http.Request) {
	image := xmux.Var(r)["image"]
	f, err := os.Open(filepath.Join(goconfig.ReadString("store.image", "image"), image))
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	w.Header().Add("content-type", "image/jpeg")
	io.Copy(w, f)
}

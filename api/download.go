package api

import (
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func DownLoadKey(w http.ResponseWriter, r *http.Request) {
	path := filepath.Join(
		// goconfig.ReadPath("key.dir", "D:\\迅雷下载\\"),
		goconfig.ReadPath("key.dir", "/home/app/hugo_backend/public/json/key"),
		xmux.Var(r)["date"],
		xmux.Var(r)["filename"],
	)
	w.Header().Set("content-type", "application/octet-stream")
	f, err := os.Open(path)
	if err != nil {
		golog.Error(err)
		w.WriteHeader(404)
		return
	}
	defer f.Close()
	io.Copy(w, f)
}

func DownLoadRule(w http.ResponseWriter, r *http.Request) {

	typ := xmux.Var(r)["type"]
	switch typ {
	case "images":
		w.Header().Set("content-type", "image/jpg")
	case "audios":
		w.Header().Set("content-type", "video/mp4")
	default:
		w.WriteHeader(404)
		return
	}
	path := filepath.Join(
		goconfig.ReadPath("static.dir", "/home/app/hugo_backend/public/mysource"),
		xmux.Var(r)["type"],
		xmux.Var(r)["filename"],
	)
	f, err := os.Open(path)
	if err != nil {
		golog.Error(err)
		w.WriteHeader(404)
		return
	}
	defer f.Close()
	io.Copy(w, f)

}

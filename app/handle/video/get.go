package video

import (
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/xmux"
)

func GetVideo(w http.ResponseWriter, r *http.Request) {
	dir := xmux.Var(r)["dir"]
	name := xmux.Var(r)["name"]
	w.Header().Set("Content-Type", "video/mp4")
	// w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Download-Options", "noopen")
	file := filepath.Join(goconfig.ReadString("store.video", "video"), dir, name)
	f, err := os.Open(file)
	if err != nil {
		w.WriteHeader(404)
		return
	}
	defer f.Close()
	http.ServeContent(w, r, name, time.Now(), f)
}

func GetImage(w http.ResponseWriter, r *http.Request) {
	dir := xmux.Var(r)["dir"]
	name := xmux.Var(r)["name"]
	w.Header().Set("Content-Type", "image/jpeg")
	// w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Download-Options", "noopen")
	file := filepath.Join(goconfig.ReadString("store.image", "image"), dir, name)
	f, err := os.Open(file)
	if err != nil {
		w.WriteHeader(404)
		return
	}
	defer f.Close()
	http.ServeContent(w, r, name, time.Now(), f)
}

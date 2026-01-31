package video

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
)

func UploadVideo(w http.ResponseWriter, r *http.Request) {
	fh, h, err := r.FormFile("file")
	if err != nil {
		golog.Error(err)
		return
	}
	// 文件目录
	temp := fmt.Sprintf("%d", time.Now().UnixNano())
	ext := filepath.Ext(h.Filename)
	os.MkdirAll(goconfig.ReadString("store.video", "video"), 0755)
	dir := filepath.Join(goconfig.ReadString("store.video", "video"), temp)
	if err = os.MkdirAll(dir, 0755); err != nil {
		golog.Error(err)
	}

	// 这是目录的本地位置
	audioFilePath := filepath.Join(dir, temp+ext)
	f, err := os.OpenFile(audioFilePath, 0755, os.FileMode(os.O_CREATE)|os.FileMode(os.O_WRONLY)|os.FileMode(os.O_APPEND))
	if err != nil {
		golog.Error(err)
	}
	_, err = io.Copy(f, fh)
	if err != nil {
		golog.Error(err)
	}
	// 这个是返回url的后部分
	w.Write([]byte(fmt.Sprintf(`{"code": 0, "url": "%s"}`, fmt.Sprintf("/%s/%s/%s", "video", temp, temp+ext))))
}

func UploadImage(w http.ResponseWriter, r *http.Request) {
	fh, h, err := r.FormFile("image")
	if err != nil {
		golog.Error(err)
		return
	}
	// 文件目录
	temp := fmt.Sprintf("%d", time.Now().UnixNano())
	ext := filepath.Ext(h.Filename)
	os.MkdirAll(goconfig.ReadString("store.image", "image"), 0755)
	dir := filepath.Join(goconfig.ReadString("store.image", "image"), temp)
	if err = os.MkdirAll(dir, 0755); err != nil {
		golog.Error(err)
	}

	// 这是目录的本地位置
	audioFilePath := filepath.Join(dir, temp+ext)
	f, err := os.OpenFile(audioFilePath, 0755, os.FileMode(os.O_CREATE)|os.FileMode(os.O_WRONLY)|os.FileMode(os.O_APPEND))
	if err != nil {
		golog.Error(err)
	}
	_, err = io.Copy(f, fh)
	if err != nil {
		golog.Error(err)
	}
	// 这个是返回url的后部分
	w.Write([]byte(fmt.Sprintf(`{"code": 0, "url": "%s"}`, fmt.Sprintf("/%s/%s/%s", "image", temp, temp+ext))))
}

package user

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

type ResponseProfile struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Token    string `json:"token"`
	PostUrl  string `json:"post_url"`
	Coin     int    `json:"coin"`
}

func Profile(w http.ResponseWriter, r *http.Request) {
	// 用户登录
	uid := xmux.GetInstance(r).Get("uid").(int64)

	user := &model.User{
		ID: uid,
	}
	err := user.GetProfile()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}

	rp := &ResponseProfile{
		ID:       uid,
		Username: user.UserName,
		Token:    user.Token,
		PostUrl:  user.PostUrl,
		Coin:     user.Coin,
	}
	res := &resp.Response{
		Data: rp,
	}
	w.Write(res.Marshal())
}

func UploadImage(w http.ResponseWriter, r *http.Request) {
	uid := xmux.GetInstance(r).Get("uid").(int64)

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
	avatar := fmt.Sprintf("/%s/%s/%s", "image", temp, temp+ext)
	user := model.User{
		ID:     uid,
		Avatar: avatar,
	}
	err = user.Update()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write([]byte(fmt.Sprintf(`{"code": 0, "url": "%s"}`, avatar)))
}

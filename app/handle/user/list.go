package user

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

type ResponseUsers struct {
	Code int    `json:"code"`
	Msg  string `json:"Msg"`
	Data []User `json:"data"`
}

type User struct {
	ID         int64           `json:"id,omitempty"`
	Role       model.Role      `json:"role,omitempty"` // 角色id
	UserName   string          `json:"username,omitempty"`
	NickName   string          `json:"nickname,omitempty"`
	Avatar     string          `json:"avatar,omitempty"`
	Status     bool            `json:"status,omitempty"`
	LoginIp    string          `json:"login_ip,omitempty"`
	LoginTime  int64           `json:"login_time,omitempty"`
	CreateTime int64           `json:"create_time,omitempty"`
	UserCate   model.FtpServer `json:"ftp,omitempty"` // ftp 服务器 id
}

func List(w http.ResponseWriter, r *http.Request) {
	// 这个路由只有管理员能访问， 所以，如果不是超级管理员就是普通管理员
	uid := xmux.GetInstance(r).Get("uid").(int64)
	users, err := model.GetAllUsers(uid)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	ru := &resp.Response{
		Data: users,
	}

	w.Write(ru.Marshal())
}

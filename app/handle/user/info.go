package user

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

type ResponseUserInfo struct {
	NickName string   `json:"nickname"`
	UserName string   `json:"username"`
	Roles    []string `json:"roles"`
	Avatar   string   `json:"avatar"`
	IsAdmin  int      `json:"isadmin"` // 0 是普通用户， 1 是超级管理员， 2 ： 管理员
	Uid      int64    `json:"uid"`     // 0 是普通用户， 1 是超级管理员， 2 ： 管理员
	Chats    []int64  `json:"chats"`   // 聊天组
	Friends  []int64  `json:"friends"` // 好友
}

func UserInfo(w http.ResponseWriter, r *http.Request) {
	// 用户登录
	uid := xmux.GetInstance(r).Get("uid").(int64)

	user := &model.User{
		ID: uid,
	}

	err := user.GetUserById()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	isAdmin := 0
	if uid == goconfig.ReadInt64("server.adminId", 1) {
		isAdmin = 1
	} else if user.RoleId == 1 {
		isAdmin = 2
	}

	ru := &ResponseUserInfo{
		NickName: user.NickName,
		UserName: user.UserName,
		Roles:    make([]string, 0),
		Avatar:   user.Avatar,
		IsAdmin:  isAdmin,
		Uid:      uid,
		Chats:    user.Chats,
		Friends:  user.Friends,
	}

	if uid == goconfig.ReadInt64("server.adminId", 1) {
		ru.Roles = []string{"admin"}
	} else {
		// 获取 roleid对应的
		roles, err := model.GetRoleByPerm(user.RoleId, user.Perm)
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}
		ru.Roles = roles
		if isAdmin > 0 {
			ru.Roles = append(ru.Roles, "user", "project")
		}
	}

	resp := resp.Response{}
	resp.Data = ru
	w.Write(resp.Marshal())
}

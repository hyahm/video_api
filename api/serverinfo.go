package api

import (
	"api/model"
	"api/resp"
	"net/http"
	"strconv"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

type RequestServerInfo struct {
	Category string `json:"category"` // 大分类名
}

type ResponseServerInfo struct {
	Project model.Project    `json:"project"`
	Server  model.ServerInfo `json:"server"`
}

func GetServerInfo(w http.ResponseWriter, r *http.Request) {
	// 根据分类找到项目
	id := xmux.Var(r)["id"]
	project_id, _ := strconv.ParseInt(id, 10, 64)
	project := model.Project{
		ID: project_id,
	}
	err := project.Get()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	server := model.ServerInfo{}
	// 根据serverid获取资源服务器的host
	err = server.GetServerInfoById(project.ServerId)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	rsi := ResponseServerInfo{
		Project: project,
		Server:  server,
	}
	res := resp.Response{
		Data: rsi,
	}
	w.Write(res.Marshal())
}

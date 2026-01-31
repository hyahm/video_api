package api

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

type RequestProject struct {
	FtpUser string `json:"ftp_user"` // ftp 用户
	FtpHost string `json:"host"`     // ftp地址
}

func GetProjectDir(w http.ResponseWriter, r *http.Request) {
	rp := xmux.GetInstance(r).Data.(*RequestProject)
	projectId, err := model.GetProjectByIpAndFtpUser(rp.FtpHost, rp.FtpUser)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	var project string
	if projectId > 0 {
		_, project, err = model.GetProjectDirById(projectId)
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}
	}

	res := resp.Response{
		Data: struct {
			ProjectId  int64  `json:"project_id"`
			ProjectDir string `json:"project"`
		}{
			ProjectId:  projectId,
			ProjectDir: project,
		},
	}
	w.Write(res.Marshal())
}

func GetProjectDirById(w http.ResponseWriter, r *http.Request) {
	project_id := xmux.Var(r)["id"]
	pid, project, err := model.GetProjectDirById(project_id)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}

	res := resp.Response{
		Data: struct {
			ProjectId  int64  `json:"project_id"`
			ProjectDir string `json:"project"`
		}{
			ProjectId:  pid,
			ProjectDir: project,
		},
	}
	w.Write(res.Marshal())
}

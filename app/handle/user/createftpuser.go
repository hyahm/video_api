package user

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func FtpUserCreate(w http.ResponseWriter, r *http.Request) {
	uid := xmux.GetInstance(r).Get("uid").(int64)
	ftpuser := xmux.GetInstance(r).Data.(*model.FtpUser)
	ftpuser.UID = uid
	err := ftpuser.CreateFtpUser()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	// 增加ftp 用户
	ftp := &model.FtpServer{}
	err = ftp.GetFtpById(ftpuser.FtpId)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	// 生成 ftp 账号
	switch goconfig.ReadString("server.ftp") {
	case "vsftp":
		err = ftp.AddVsftpUser(ftpuser.UserName, ftpuser.Password)
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}
	default:
		err = ftp.AddFtpUser(ftpuser.UserName, ftpuser.Password)
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}
	}

	res := resp.Response{
		ID: ftpuser.ID,
	}
	w.Write(res.Marshal())
}

func FtpUserDelete(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	ftpuser, err := model.GetFtpUserbyId(id)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	// 增加ftp 用户
	ftp := &model.FtpServer{}
	err = ftp.GetFtpById(ftpuser.FtpId)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	// 生成 ftp 账号
	switch goconfig.ReadString("server.ftp") {
	case "vsftp":
		err = ftp.DelVsftpUser(ftpuser.UserName)
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}
	default:
		err = ftp.DelFtpUser(ftpuser.UserName)
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}
	}

	// 同时删除ftp 用户
	err = model.DeleteFtpUsers(id)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write(resp.Sucess())
}

func FtpUserUpdate(w http.ResponseWriter, r *http.Request) {
	ftpuser := xmux.GetInstance(r).Data.(*model.FtpUser)
	effect, err := ftpuser.UpdateFtpUsers()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	if effect > 0 {
		// 更新ftp账号
		// 增加ftp 用户
		ftp := &model.FtpServer{}
		err = ftp.GetFtpById(ftpuser.FtpId)
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}
		// 生成 ftp 账号
		switch goconfig.ReadString("server.ftp") {
		case "vsftp":
			golog.Info(ftpuser.UserName)
			golog.Info(ftpuser.Password)
			err = ftp.UpdateVsftpUser(ftpuser.UserName, ftpuser.Password)
			if err != nil {
				golog.Error(err)
				w.Write(resp.ErrorE(err))
				return
			}
		default:
			err = ftp.UpdateFtpUser(ftpuser.UserName, ftpuser.Password)
			if err != nil {
				golog.Error(err)
				w.Write(resp.ErrorE(err))
				return
			}
		}

	}
	w.Write(resp.Sucess())
}

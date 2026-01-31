package user

import (
	"api/auth"
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/xmux"
)

func Update(w http.ResponseWriter, r *http.Request) {
	user := xmux.GetInstance(r).Data.(*model.User)
	if user.Password != "" {
		// 需要修改密码
		err := user.GetCode()
		if err != nil {
			resp.ErrorE(err)
			return
		}
		user.PwdView = user.Password
		user.Password = auth.EncryptPassword(user.Password, user.Code)
		// 修改ftp
		// err = user.GetFtp()
		// if err != nil {
		// 	resp.ErrorE(err)
		// 	return
		// }
		// // 拿到ftp 的信息
		// ftp := &model.Ftp{}

		// err = ftp.GetFtpById(user.FtpId)
		// if err != nil {
		// 	resp.ErrorE(err)
		// 	return
		// }
		// // 修改ftp 密码
		// err = ftp.UpdateVsftpUser(user.UserName, user.PwdView)
		// if err != nil {
		// 	resp.ErrorE(err)
		// 	return
		// }

	}
	// 修改数据库密码
	err := user.Update()
	if err != nil {
		resp.ErrorE(err)
		return
	}
	w.Write(resp.Sucess())
}

package user

import (
	"api/auth"
	"api/model"
	"api/resp"
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func Create(w http.ResponseWriter, r *http.Request) {

	user := xmux.GetInstance(r).Data.(*model.User)
	uid := xmux.GetInstance(r).Get("uid").(int64)
	user.CreateTime = time.Now().Unix()
	// 随机生成 code
	rand.Seed(time.Now().UnixNano())
	user.PwdView = user.Password
	user.Code = fmt.Sprintf("%d", rand.Intn(90000)+10000)
	// 根据code 生成密码
	user.Password = auth.EncryptPassword(user.Password, user.Code)

	// 需要生成 iv , key_name, key_url
	var err error
	user.IV, user.KeyName, err = auth.MakeIv()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	user.KeyUrl = "/iv/" + user.KeyName

	ftp := &model.FtpServer{}
	err = ftp.GetFtpById(user.FtpId)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	// 生成 ftp 账号
	user.CreateId = uid
	// err = ftp.AddUser(user.UserName, user.PwdView)
	// if err != nil {
	// 	golog.Error(err)
	// 	w.Write(resp.ErrorE(err))
	// 	return
	// }

	err = user.Insert()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write(resp.Sucess())
}

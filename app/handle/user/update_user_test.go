package user

import (
	"api/auth"
	"api/model"
	"api/resp"
	"testing"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
)

func TestUpdatePassword(t *testing.T) {
	defer golog.Sync()
	err := goconfig.InitConf("kaisa.ini")
	if err != nil {
		panic(err)
	}

	// 初始化日志, 自动清理超过10天的日志
	golog.InitLogger(goconfig.ReadString("log.path", ""),
		goconfig.ReadInt64("log.size", 0), goconfig.ReadBool("log.day", false), 30)
	// 初始化mysql
	err = model.InitMysql()
	if err != nil {
		panic(err)
	}
	user := &model.User{
		ID:       1,
		Password: "S7aMN1UMlb#4JTMX$j",
	}
	if user.Password != "" {
		// 需要修改密码
		err := user.GetCode()
		if err != nil {
			resp.ErrorE(err)
			return
		}
		user.PwdView = user.Password
		user.Password = auth.EncryptPassword(user.Password, user.Code)

	}
	// 修改数据库密码
	err = user.Update()
	if err != nil {
		resp.ErrorE(err)
		return
	}
	t.Log("ok")
}

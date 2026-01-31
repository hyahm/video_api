package main

import (
	"api/app"
	"api/app/handle/chat"
	"api/model"
	"api/queue"
	_ "embed"
	"os"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
)

func main() {
	defer golog.Sync()
	golog.Level = golog.DEBUG
	// 初始化配置文件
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
	// websocket的接收转发器
	os.MkdirAll(goconfig.ReadString("store.image", "image"), 0755)
	go chat.ReceiveMsg()
	// 初始化redis
	queue.InitQueue()
	// 退出前保存日志
	app.Run()

}

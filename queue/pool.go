package queue

import (
	"api/pkg"
	"encoding/json"
	"errors"

	"github.com/hyahm/golog"
)

func AddPool(data *pkg.PoolStruct) error {
	err := data.Check()
	if err != nil {
		return err
	}
	send, err := json.Marshal(data)
	if err != nil {
		return err
	}
	golog.Info(string(send))
	ok, err := IsDownloading(data.Name)
	if err != nil {
		return err
	}
	if ok {
		return errors.New("正在处理")
	}
	pool := rconn.NewSet()
	_, err = pool.SAdd("pool", send)

	return err
}

// 删除操作
func AddDeleteRun(name string) error {
	ok, err := IsDownloading(name)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("找不到任务")
	}
	delete := rconn.NewSet()
	_, err = delete.SAdd("hugo_delete", name)

	return err
}

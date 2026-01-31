package queue

import (
	"api/model"
	"encoding/json"
	"errors"

	"github.com/hyahm/golog"
)

const KEY = "rotate"

type RequestRotate struct {
	Identifier string `json:"identifier"`
	User       string `json:"user"`
	Rule       string `json:"rule"`
	ResourceId int64  `json:"resource_id"`
	ProjectId  int64  `json:"project_id"`
	Category   string `json:"category"`
	Rotate     int    `json:"rotate"`
	Ip         string `json:"ip"`
	ProjectDir string `json:"project_dir"`
	Root       string `json:"root"`
}

func (value *RequestRotate) AddRotate() error {
	rotate := rconn.NewSet()

	resource, err := model.GetResourceById(value.ResourceId)
	if err != nil {
		golog.Error(err)
		return err
	}
	value.Ip = resource.Ip
	value.Root = resource.Root

	project, err := model.GetProjectById(value.ProjectId)
	if err != nil {
		golog.Error(err)
		return err
	}
	value.ProjectDir = project.Dir
	golog.Info(value.Identifier + ".json")
	send, err := json.Marshal(value)
	if err != nil {
		return err
	}
	ok, err := IsDownloading(value.Identifier + ".json")
	if err != nil {
		golog.Error(err)
		return err
	}
	if ok {
		return errors.New("正在旋转")
	}
	AddDownloading(value.Identifier + ".json")
	golog.Info(string(send))
	rotate.SAdd(KEY, send)
	// 修改状态
	video, err := model.ExsitVideo(value.User, value.Rule, value.Identifier)
	// uid, err := model.GetUserIdByUsername(rus.User)
	if err != nil {
		return err
	}

	video.Msg = "等待旋转"
	video.Status = 6
	// 修改状态
	_, err = video.UpdateVideoStatus()
	return err
}

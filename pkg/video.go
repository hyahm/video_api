package pkg

import (
	"api/model"
	"errors"
)

// json 的格式
type PoolStruct struct {
	Category   string         `json:"category"`
	Identifier string         `json:"identifier"`
	Name       string         `json:"name"`
	User       string         `json:"user"`
	Comefrom   int            `json:"comefrom"`
	Rule       string         `json:"rule"`
	Filename   string         `json:"filename"`
	Video      model.Title    `json:"video"`
	OverWrite  bool           `json:"overwrite"`
	UploadUid  int64          `json:"upload_uid"`
	Owner      string         `json:"owner"`
	IsUpload   bool           `json:"isupload"`
	Resource   model.Resource `json:"resource"`
	Project    string         `json:"project"`
	ProjectID  int64          `json:"project_id"`
	Coin       int            `json:"coin"`
	Size       int64          `json:"size"`
}

func (ps *PoolStruct) Check() error {
	if ps.Identifier == "" {
		return errors.New("identifier 不能为空")
	}
	if ps.User == "" {
		return errors.New("user 不能为空")
	}
	if ps.Owner == "" {
		return errors.New("owner 不能为空")
	}
	if ps.Name == "" {
		ps.Name = ps.Identifier + ".json"
	} else {
		if ps.Name[len(ps.Name)-4:] != "json" {
			ps.Name = ps.Name + ".json"
		}
	}
	if ps.Rule == "" {
		return errors.New("rule 不能为空")
	}
	if ps.Video.Title == "" {
		return errors.New("title 不能为空")
	}
	if ps.Video.Cat == "" {
		return errors.New("cat 不能为空")
	}
	if ps.Video.Subcat == "" {
		return errors.New("subcat 不能为空")
	}
	return nil
}

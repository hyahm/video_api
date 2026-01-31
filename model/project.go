package model

import (
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
	"github.com/hyahm/gosql"
)

type Project struct {
	ID            int64   `json:"id" db:"id,default"`
	Uid           int64   `json:"uid" db:"uid"`
	ServerId      int64   `json:"server_id"  db:"server_id"`
	DownloadPath  string  `json:"download_path"  db:"download_path,force"`
	PlayPath      string  `json:"play_path" db:"play_path,force"`
	ThumbnailPath string  `json:"thumbnail_path" db:"thumbnail_path,force"`
	CoverPath     string  `json:"cover_path" db:"cover_path,force"`
	PreviewPath   string  `json:"preview_path" db:"preview_path,force"`
	Name          string  `json:"name" db:"name"`
	Dir           string  `json:"dir" db:"dir"`
	Uids          []int64 `json:"uids" db:"uids"`
	DownloadUrl   string  `json:"download_url" db:"download_url,force"`
	PlayUrl       string  `json:"play_url" db:"play_url,force"`
	ThumbnailUrl  string  `json:"thumbnail_url" db:"thumbnail_url,force"`
	CoverUrl      string  `json:"cover_url" db:"cover_url,force"`
	PreviewUrl    string  `json:"preview_url" db:"preview_url,force"`
}

func GetProjectDirById(id interface{}) (int64, string, error) {
	var dir string
	var pid int64
	err := DB.GetOne(`select id, dir from project where id=?`, id).Scan(&pid, &dir)
	return pid, dir, err
}

// 获取pid
func (project *Project) GetProjectByCategory(category string) error {
	return DB.GetOne(`select pid from category where name=? or english=?`, category, category).Scan(&project.ID)
}

func (project *Project) Get() error {
	result := DB.Select(&project, "select * from project where id=?", project.ID)
	return result.Err
}

func GetAllProjectMap(uid int64) ([]KeyName, error) {
	kns := make([]KeyName, 0)
	var err error
	var rows *sql.Rows
	if uid == goconfig.ReadInt64("server.adminId", 1) {
		rows, err = DB.GetRows(`select id,name from project`)
	} else {
		rows, err = DB.GetRows(`select id,name from project where json_contains(uids, json_array(?)) or uid=?`, uid, uid)
	}
	if err != nil {
		golog.Error(err)
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		kn := KeyName{}
		err = rows.Scan(&kn.ID, &kn.Name)
		if err != nil {
			golog.Error(err)
			continue
		}
		kns = append(kns, kn)
	}
	return kns, nil
}

func GetMySpiderUids(uid int64) ([]int64, error) {
	// 获取所属项目的所有用户上传的文件

	rows, err := DB.GetRows("select uids from project where json_contains(uids, json_array(?))", uid) // 拿到所有的所属用户
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	uids := make([]int64, 0)
	//需要去重
	um := make(map[int64]struct{})

	for rows.Next() {
		var ub []byte
		err = rows.Scan(&ub)
		if err != nil {
			golog.Error(err)
			continue
		}
		temp := make([]int64, 0)
		err := json.Unmarshal(ub, &temp)
		if err != nil {
			golog.Error(err)
			continue
		}
		for _, v := range temp {
			um[v] = struct{}{}
		}
	}
	for k := range um {
		uids = append(uids, k)
	}
	return uids, nil
}

// 获取用户的项目uids
func GetMyProjectIdByUid(uid int64) ([]int64, error) {
	rows, err := DB.GetRows("select user_id from ftpuser where project_id in (select id from project where uid=? or json_contains(uids, json_array(?)))", uid, uid) // 拿到所有的所属用户
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	uids := make([]int64, 0)
	//需要去重

	for rows.Next() {
		var id int64
		err = rows.Scan(&id)
		if err != nil {
			golog.Error(err)
			continue
		}
		uids = append(uids, id)
	}
	return uids, nil
}

// 查询所有
func GetAllProject(uid int64) ([]Project, error) {
	ps := make([]Project, 0)
	if uid == goconfig.ReadInt64("server.adminId", 1) {
		result := DB.Select(&ps, "select * from project")
		if result.Err != nil {
			return nil, result.Err
		}
		return ps, nil
	}
	result := DB.Select(&ps, "select * from project where uid=?", uid)
	if result.Err != nil {
		return nil, result.Err
	}
	return ps, nil
}

// 修改

func (p *Project) Update() error {
	result := DB.UpdateInterface(p, "update project set $set where id=?", p.ID)
	return result.Err
}

// 增加
func (p *Project) Create() error {
	result := DB.InsertInterfaceWithID(p, "insert into project($key) value($value)")
	if result.Err != nil {
		return result.Err
	}
	p.ID = result.LastInsertId
	return nil
}

// 删除
func DeleteProject(uid int64, id interface{}) error {
	var result gosql.Result

	if uid == goconfig.ReadInt64("server.adminId", 1) {
		result = DB.Delete("delete from project where id=?", id)

	} else {
		result = DB.Delete("delete from project where id=? and uid=?", id, uid)

	}

	if result.RowsAffected == 0 {
		return errors.New("rm error")
	}
	return result.Err
}

// 删除
func GetProjectById(id interface{}) (Project, error) {
	p := Project{}
	result := DB.Select(&p, "select * from project where id=?", id)
	return p, result.Err
}

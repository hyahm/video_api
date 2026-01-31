package model

import (
	"database/sql"
	"errors"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
	"github.com/hyahm/gosql"
)

// `id` int(11) NOT NULL AUTO_INCREMENT,
// `server_ip` varchar(255) DEFAULT '' COMMENT '服务器ip地址',
// `route` varchar(255) DEFAULT '' COMMENT '路径',
// `format` varchar(255) DEFAULT '' COMMENT '视频地址',
// `hls` varchar(255) DEFAULT '' COMMENT 'hls',
// `thumbnail` varchar(255) DEFAULT '' COMMENT '缩略图',
// `cover_map` varchar(255) DEFAULT '' COMMENT '封面图',
// `preview_long_image` varchar(255) DEFAULT '' COMMENT '预览长图',
// `create_time` int(11) DEFAULT '0',
// `update_time` int(11) DEFAULT '0',
// `title` varchar(255) DEFAULT '' COMMENT '服务器名称',
// `format_url` varchar(255) DEFAULT '' COMMENT '视频地址',
// `hls_url` varchar(255) DEFAULT '' COMMENT 'hls',
// `thumbnail_url` varchar(255) DEFAULT '' COMMENT '缩略图',
// `cover_map_url` varchar(255) DEFAULT '' COMMENT '封面图',
// `preview_long_image_url` varchar(255) DEFAULT '' COMMENT '预览长图',

type ServerInfo struct {
	ID              int64   `json:"id" db:"id,default"`
	Host            string  `json:"server_ip,omitempty" db:"server_ip"`
	Title           string  `json:"title,omitempty" db:"title"`
	Uids            []int64 `json:"uids" db:"uids"`
	ServerType      int     `json:"server_type" db:"server_type"`
	Endpoint        string  `json:"endpoint" db:"endpoint"`
	AccessKeyID     string  `json:"access_key_id" db:"access_key_id"`
	AccessKeySecret string  `json:"access_key_secret" db:"access_key_secret"`
	Bucket          string  `json:"bucket" db:"bucket"`
	Region          string  `json:"region" db:"region"`
}

var ErrID = errors.New("id must be more than 0")

func (si *ServerInfo) GetServerInfoById(id interface{}) error {
	result := DB.Select(&si, "select * from server_list where id=?", id)
	return result.Err
}

func (si *ServerInfo) GetServerInfoByCategory(category string) error {
	result := DB.Select(&si, `select * from server_list 
	where id=(select server_id from category where name=? or english=?)`, category, category)
	return result.Err
}

func (si *ServerInfo) Delete(id interface{}) error {
	result := DB.Delete("delete from server_list where id=?", id)
	return result.Err
}

func (si *ServerInfo) Update() error {
	result := DB.UpdateInterface(si, "update server_list set $set where id=?", si.ID)
	return result.Err
}

func (si *ServerInfo) Insert() error {

	result := DB.InsertInterfaceWithID(si, "insert into server_list($key) values($value)")
	if result.Err != nil {
		golog.Error(result.Sql)
		return result.Err
	}

	si.ID = result.LastInsertId
	return nil
}

func GetAllServerInfos(uid int64) ([]ServerInfo, error) {
	ss := make([]ServerInfo, 0)
	var result gosql.Result
	if uid == goconfig.ReadInt64("server.adminId", 1) {
		result = DB.Select(&ss, `select * from server_list`)
	} else {
		result = DB.Select(&ss, `select * from server_list where json_contains(uids, json_array(?))`, uid)
	}

	return ss, result.Err
}

func GetAllServerMap(uid int64) ([]KeyName, error) {
	kns := make([]KeyName, 0)
	var err error
	var rows *sql.Rows
	if uid == goconfig.ReadInt64("server.adminId", 1) {
		rows, err = DB.GetRows(`select id,title from server_list`)
	} else {
		rows, err = DB.GetRows(`select id,title from server_list where json_contains(uids, json_array(?))`, uid)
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

// // 获取唯一的一条数据
func NewServerInfo(id interface{}, uid int64) (*ServerInfo, error) {
	// 数据有很多， 只保留一行
	si := &ServerInfo{}
	var result gosql.Result
	if uid == goconfig.ReadInt64("server.adminId", 1) {
		result = DB.Select(&si, `select * from server_list where id=?`, id)
	} else {
		result = DB.Select(&si, `select * from server_list where id=? and json_contains(uids, json_array(?))`, id, uid)
	}

	return si, result.Err
}

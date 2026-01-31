package model

import (
	"database/sql"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
)

type KeyName struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// 用户不一样， 拿到的数据也是不一样
func GetUserKeyName(uid int64) ([]KeyName, error) {
	kns := make([]KeyName, 0)
	var err error
	var rows *sql.Rows
	if uid == goconfig.ReadInt64("server.adminId", 1) {
		// 如果是超级管理员， 那么拿到所有的
		rows, err = DB.GetRows("select id, username from users")
		if err != nil {
			golog.Error(err)
			return nil, err
		}

	} else {
		rows, err = DB.GetRows("select id, username from users where create_id=? or id=?", uid, uid)
		if err != nil {
			golog.Error(err)
			return nil, err
		}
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

// 用户不一样， 拿到的数据也是不一样
func GetPublishUserKeyName(uid int64) ([]KeyName, error) {
	// 获取所有ftp用户的
	kns := make([]KeyName, 0)
	var err error
	var rows *sql.Rows

	if uid == goconfig.ReadInt64("adminId", 1) {
		rows, err = DB.GetRows("select id, username from users where id in (select user_id from ftpuser)")
		if err != nil {
			golog.Error(err)
			return nil, err
		}
	} else {
		rows, err = DB.GetRows("select id, username from users where id in (select user_id from ftpuser where project_id in (select id from project where uid=? or json_contains(uids, json_array(?))))", uid, uid)
		if err != nil {
			golog.Error(err)
			return nil, err
		}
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

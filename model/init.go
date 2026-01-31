package model

import (
	"api/cache"
	_ "embed"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
	"github.com/hyahm/gosql"
)

//go:embed hugo.sql
var sqlQuery string

var DB *gosql.Db

func InitMysql() error {
	// 初始化mysql
	conf := &gosql.Sqlconfig{

		Host:            goconfig.ReadString("mysql.host", "23.225.165.42"),
		Port:            goconfig.ReadInt("mysql.port", 3306),
		UserName:        goconfig.ReadString("mysql.username", "test"),
		Password:        goconfig.ReadPassword("mysql.password", "p4yzlg9ESLlnq4vVYxFJ7@QW4eJnk3DQfYp@^W"),
		MaxOpenConns:    10,
		MaxIdleConns:    10,
		Charset:         "utf8mb4",
		MultiStatements: true,
		Debug:           true,
	}
	var err error
	DB, err = conf.NewMysqlDb()
	if err != nil {
		golog.Error(err)
		return err
	}
	DB, err = DB.Use(goconfig.ReadString("mysql.db", "shop"))
	if err != nil {
		golog.Error(err)
		return err
	}
	// 创建表
	// rows, err := DB.Query(sqlQuery)
	// defer rows.Close()
	initCache()
	return DB.Ping()
}

func initCache() {
	rows, err := DB.GetRows("select id,page from perm")
	if err != nil {
		return
	}

	for rows.Next() {
		var id cache.Page
		var value string
		err = rows.Scan(&id, &value)
		if err != nil {
			continue
		}
		switch value {
		case "manager":
			cache.ManagerPermId = id.ToInt64()
		case "pool":
			cache.PoolPermId = id.ToInt64()
		case "spider":
			cache.SpiderPermId = id.ToInt64()
		case "upload":
			cache.UploadPermId = id.ToInt64()
		case "video":
			cache.VideoPermId = id.ToInt64()
		}
		cache.Perms.Set(id, value)
	}
	// 找到管理员的roleid
	// DB.GetOne("select id from role where json_contains(roles, json_array(?))", managerID).Scan(&cache.ManagerRoleId)

}

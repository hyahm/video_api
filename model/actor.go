package model

import "database/sql"

type Actor struct {
	// 演员表
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func GetActorIdByActor(actor string) (int64, error) {
	// 演员表， 存在就返回id， 不存在就创建
	var id int64
	err := DB.GetOne("select id from actor where name=?", actor).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err == sql.ErrNoRows {
		result := DB.Insert("insert into actor(name) values(?)", actor)
		return result.LastInsertId, result.Err
	}
	return 0, err
}

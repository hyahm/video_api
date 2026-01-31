package model

import "database/sql"

type Director struct {
	// 导演表
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func GetDirectorIdByDirector(director string) (int64, error) {
	// 演员表， 存在就返回id， 不存在就创建
	var id int64
	err := DB.GetOne("select id from director where name=?", director).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err == sql.ErrNoRows {
		result := DB.Insert("insert into director(name) values(?)", director)
		return result.LastInsertId, result.Err
	}
	return 0, err
}

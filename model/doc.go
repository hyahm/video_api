package model

import "github.com/hyahm/goconfig"

// 文档管理

type Doc struct {
	ID    int64  `json:"id" db:"id,default"`
	Title string `json:"title" db:"title"`
	Text  string `json:"text" db:"text"`
	Perm  int    `json:"perm" db:"perm"` // 0: 所有人可见 1： 普通用户可见 2： 管理可见  3： 超级管理员可见
}

func getPerm(uid int64) []int {
	if uid == goconfig.ReadInt64("server.adminId", 1) {
		return []int{0, 1, 2, 3}
	}
	if uid > 0 {
		return []int{0, 1}
	}
	return []int{0}
}

func GetAllDocs(uid int64) ([]Doc, error) {
	perms := getPerm(uid)
	docs := make([]Doc, 0)
	result := DB.SelectIn(&docs, "select * from doc where perm in (?)", perms)
	return docs, result.Err
}

func (doc *Doc) Save() error {
	if doc.ID > 0 {
		// 修改
		result := DB.UpdateInterface(doc, "update doc set $set where id=?", doc.ID)
		return result.Err
	} else {
		// 新增
		result := DB.InsertInterfaceWithID(doc, "insert into doc($key) value($value)")
		if result.Err != nil {
			return result.Err
		}
		doc.ID = result.LastInsertId
		return nil
	}
}

func (doc *Doc) Delete() error {
	result := DB.Delete("delete from doc where id=?", doc.ID)
	return result.Err
}

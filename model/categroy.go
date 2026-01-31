package model

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
	"github.com/hyahm/gosql"
)

type IDS []int64

type Category struct {
	Id        int64   `json:"id" db:"id,default"`
	English   string  `json:"english" db:"english"` // 分类英文名， 文件夹命名 唯一索引
	Name      string  `json:"name" db:"name"`
	Pid       int64   `json:"pid" db:"pid"` // 服务器信息id
	SubCateId []int64 `json:"subcate" db:"subcate,force"`
	Uid       int64   `json:"uid" db:"uid"`
}

func UpdateSubcategory(cid interface{}, uid int64, names []string) error {
	// 找到这个分类现在有subcate

	var subcate []byte
	var err error
	if goconfig.ReadInt64("server.adminId", 1) == uid {
		// 管理员
		err = DB.GetOne("select subcate from category where id=?", cid).Scan(&subcate)
	} else {
		// 管理员用户
		uids, err := GetUserByMridAndManagerUid(uid)
		if err != nil {
			return err
		}
		err = DB.GetOneIn("select subcate from category where id=? and uid in (?)", cid, uids).Scan(&subcate)
	}
	if err != nil {
		golog.Error(err)
		return err
	}
	ids := make([]int64, 0)
	json.Unmarshal(subcate, &ids)
	golog.Info(ids)
	// 找到新增的分类的id
	rows, err := DB.GetRowsIn("select id from subcategory where name in (?)", names)
	if err != nil {
		golog.Error(err)
		return err
	}
	// 合并
	idMap := make(map[int64]struct{})
	for _, v := range ids {
		idMap[v] = struct{}{}
	}
	defer rows.Close()
	for rows.Next() {
		var sid int64
		err = rows.Scan(&sid)
		if err != nil {
			continue
		}
		if _, ok := idMap[sid]; !ok {
			idMap[sid] = struct{}{}
		}
	}
	// 获取合并后的值
	newids := make([]int64, 0, len(idMap))
	for k := range idMap {
		newids = append(newids, k)
	}
	// 更新
	cate := &Category{
		SubCateId: newids,
	}
	golog.Info(newids)
	golog.Info(cid)
	result := DB.UpdateInterface(cate, "update category set $set where id=?", cid)
	return result.Err
}

func DeleteSubCategory(cid interface{}, id, uid int64) error {
	// 通过 cid 删除 uid 的分类
	golog.Info("删除子分类操作")
	golog.Info("cid", cid)
	// 查出subcate
	var subcate []byte
	var err error
	if goconfig.ReadInt64("server.adminId", 1) == uid {
		err = DB.GetOne("select subcate from category where id=?", cid).Scan(&subcate)
	} else {
		err = DB.GetOne("select subcate from category where id=? and (json_contains(uids, json_array(?)) or uid=?)",
			cid, uid, uid).Scan(&subcate)
	}
	if err != nil {
		golog.Error(err)
		return err
	}
	ids := make([]int64, 0)
	json.Unmarshal(subcate, &ids)
	if len(ids) == 0 {
		golog.Error("no permission")
		return errors.New("no permission")
	}
	golog.Info(id)
	golog.Info("old: ", ids)
	for i, v := range ids {
		if v == id {
			ids = append(ids[:i], ids[i+1:]...)
			break
		}
	}
	golog.Info("new: ", ids)
	cate := &Category{
		SubCateId: ids,
	}
	golog.Info(cate)
	result := DB.UpdateInterface(cate, "update category set $set where id=?", cid)
	golog.Info(result.Sql)
	return result.Err
}

func GetCategoryById(id interface{}, uid int64) (*Category, error) {
	cate := &Category{
		SubCateId: make([]int64, 0),
	}
	var result gosql.Result
	if uid == goconfig.ReadInt64("server.adminId", 1) {
		result = DB.Select(&cate, "select * from category where id=?", id)
		return cate, result.Err
	}

	uids, err := GetUserByMridAndManagerUid(uid)
	if err != nil {
		return nil, err
	}
	result = DB.SelectIn(&cate,
		"select * from category where id=? and uid in (?)", id, uids)
	if result.Err != nil {
		return nil, result.Err
	}

	return cate, nil
}

func (c *Category) GetEnglish() error {
	return DB.GetOne("select id, english,pid from category where name=?", c.Name).Scan(
		&c.Id, &c.English, &c.Pid)
}

func (c *Category) Create(uid int64) error {
	result := DB.InsertInterfaceWithID(c, "insert into category($key) values($value) ", c.Id)
	return result.Err
}

func (c *Category) Update() error {
	if c.Id > 0 {
		result := DB.UpdateInterface(c, "update  category set $set where id=?", c.Id)
		if result.Err != nil {
			golog.Error(result.Err)
		}
		return result.Err
	} else {
		result := DB.InsertInterfaceWithID(c, "insert into  category($key) values($value) ")
		if result.Err != nil {
			golog.Error(result.Err)
		}
		c.Id = result.LastInsertId
		return nil
	}

}

func GetCategoryNameAndEnglishById(id int64) (string, string, error) {
	var name string
	var english string
	err := DB.GetOne("select name,english from category where id=?", id).Scan(&name, &english)
	if err != nil {
		return "", "", err
	}
	return name, english, nil
}

func GetSubCategoryNames(subids []int64) (string, error) {
	rows, err := DB.GetRowsIn("select name from subcategory where id in (?)", subids)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	subnames := make([]string, 0, len(subids))
	for rows.Next() {
		var subname string
		err = rows.Scan(&subname)
		if err != nil {
			continue
		}

		subnames = append(subnames, subname)
	}
	return strings.Join(subnames, ","), nil
}

// 添加或修改
func (c *Category) Add() error {
	if c.Id <= 0 {
		result := DB.InsertInterfaceWithID(c, "insert into category($key) values($value)")
		if result.Err != nil {
			return result.Err
		}
		c.Id = result.LastInsertId
		return nil
	} else {
		result := DB.UpdateInterface(c, "update category set $set where id=?", c.Id)
		return result.Err
	}
}

func Delete(cid interface{}, uid int64) error {
	// 先查看是否存在数据使用
	var result gosql.Result
	if uid == goconfig.ReadInt64("server.adminId", 1) {
		// 如果是超级管理员， 可以直接删除
		result = DB.Delete("delete from category where id=?", cid)
	} else {
		// 用户的删除只是删除用户的uid， 如果里面为空就直接删除
		// 如果是普通管理员的话
		result = DB.Delete("delete from category where id=? and uid=?", cid, uid)
	}

	if result.Err != nil {
		golog.Error(result.Err)
	}
	return result.Err
}

func GetAllCategoryList(uid int64) ([]*Category, error) {
	categories := make([]*Category, 0)
	var result gosql.Result
	if uid == goconfig.ReadInt64("server.adminId", 1) {
		result = DB.Select(&categories, "select * from category order by id asc")
	} else {
		uids, err := GetUserByMridAndManagerUid(uid)
		if err != nil {
			return nil, err
		}
		result = DB.SelectIn(&categories, "select * from category where uid in (?) or uid=? order by id asc", uids, uid)
	}
	return categories, result.Err
}

func GetAllCategoryAndSubCategoryList() ([]*Category, error) {

	catelist := make([]*Category, 0)
	rows, err := DB.GetRows("select id, english, name from category order by id asc")
	if err != nil {
		return catelist, err
	}
	defer rows.Close()
	for rows.Next() {
		cate := &Category{}
		err := rows.Scan(&cate.Id, &cate.English, &cate.Name)
		if err != nil {
			golog.Error(err)
			continue
		}

		catelist = append(catelist, cate)
	}
	return catelist, nil
}

// 通过分类和子分类名得到cid和subid
func GetCidAndSubIdByCategoryAndSubCategory(category, subcategory string) (int64, []int64, error) {
	var cid int64
	var subcat []byte
	err := DB.GetOne("select id, subcate from category where name=? or english=?", category, category).Scan(&cid, &subcat)
	if err != nil {
		golog.Error(err)
		return 0, nil, fmt.Errorf("category: %s not found", category)
	}
	subids, err := ExsitsByCidAndSubCategory(subcategory)
	return cid, subids, err
}

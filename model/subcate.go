package model

import (
	"encoding/json"
	"strings"

	"github.com/hyahm/golog"
)

type SubCategory struct {
	Id   int64  `json:"id"`
	Name string `json:"name"` // 子分类名， 与大分类一次组合成唯一索引
}

func SetSubCategoryUsed(subcid ...int64) error {
	result := DB.UpdateIn("update subcategory set used=true where id in (?)", subcid)
	return result.Err
}

func AddNamesToSucategory(names []string) error {
	args := make([]interface{}, len(names))
	for i := range names {
		args[i] = names[i]
	}
	result := DB.InsertMany("insert ignore into subcategory(name) values(?)", args...)
	return result.Err
}

func GetSubcateStringByIss(cid []int64) (string, error) {
	// 通过 cid 和 name 插入 数据， 返回一个subcategory 对象, 只能删除没有被使用的
	rows, err := DB.GetRowsIn("select name from subcategory where id in (?)", cid)
	if err != nil {
		golog.Error(err)
		return "", err
	}
	defer rows.Close()
	names := make([]string, 0)
	for rows.Next() {
		var name string
		err = rows.Scan(&name)
		if err != nil {
			continue
		}
		names = append(names, name)

	}

	return strings.Join(names, ","), nil
}

func InsertSubCategory(cid int64, name string) (*SubCategory, error) {
	// 通过 cid 和 name 插入 数据， 返回一个subcategory 对象
	sc := &SubCategory{}

	result := DB.Insert("insert into subcategory(name, category_id) values(?,?)", name, cid)
	if result.Err != nil {
		golog.Error(result.Err)
		return nil, result.Err
	}
	sc.Id = result.LastInsertId
	sc.Name = name
	return sc, nil
}

func GetAllSubCategoryByCategory(cid interface{}) ([]*SubCategory, error) {

	subcatelist := make([]*SubCategory, 0)
	rows, err := DB.GetRows("select id, name from subcategory ")
	if err != nil {
		return subcatelist, err
	}
	defer rows.Close()
	for rows.Next() {
		subcate := &SubCategory{}
		err := rows.Scan(&subcate.Id, &subcate.Name)
		if err != nil {
			golog.Error(err)
			continue
		}
		subcatelist = append(subcatelist, subcate)
	}
	return subcatelist, nil
}

// 根据大分类的id 和 子分类的字符串 返回 子分类的id数组和 error
func ExsitsByCidAndSubCategory(names string) ([]int64, error) {
	ids := make([]int64, 0)

	names = strings.ReplaceAll(names, "swag", "SWAG")
	rows, err := DB.GetRowsIn("select id from subcategory where name in (?)", strings.Split(names, ","))
	if err != nil {
		golog.Error(err)
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		err := rows.Scan(&id)
		if err != nil {
			golog.Error(err)
			continue
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// 根据大分类的id 和 子分类的字符串 返回 子分类的id数组和 error
func ExsitsByCategoryAndSubCategory(category, subcategory string, uid int64) error {
	rows, err := DB.GetRowsIn("select id from subcategory where name in (?) ", strings.Split(subcategory, ","))
	if err != nil {
		golog.Error(err)
		return err
	}
	ss := make([]int64, 0)
	defer rows.Close()
	for rows.Next() {
		var subid int64
		err = rows.Scan(&subid)
		if err != nil {
			golog.Error(err)
			continue
		}
		ss = append(ss, subid)
	}
	send, _ := json.Marshal(ss)
	var pid int64
	return DB.GetOne(`select pid from category where (name =? or english=?) and uid=? and 
		JSON_CONTAINS(subcate, ?)`, category, category, uid, string(send)).Scan(&pid)
}

// 获取子分类ids
func GetSubcategoryIds(subcate string) ([]int64, error) {
	ids := make([]int64, 0)
	rows, err := DB.GetRowsIn("select id from subcategory where name in (?)", strings.Split(subcate, ","))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		err = rows.Scan(&id)
		if err != nil {
			golog.Error(err)
			continue
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func GetCategoryId(category string, uid int64, ids []int64) (int64, error) {
	var cateId int64
	s, err := json.Marshal(ids)
	if err != nil {
		return 0, err
	}
	err = DB.GetOne("select id from category where name=? and uid=? and json_contains(subcate, ?)",
		category, uid, s).Scan(&cateId)
	return cateId, err
}

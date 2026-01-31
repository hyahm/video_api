package model

import "errors"

type Resource struct {
	ID     int64  `json:"id,omitempty" db:"id,default"`
	Name   string `json:"name,omitempty" db:"name,default"`
	User   string `json:"user,omitempty" db:"user,default"`
	Root   string `json:"root,omitempty" db:"root,default"`
	Ip     string `json:"ip,omitempty" db:"ip,default"`
	Domain string `json:"domain,omitempty" db:"domain,default"`
}

func GetResourceById(id interface{}) (Resource, error) {
	rs := Resource{}
	result := DB.Select(&rs, "select * from resource where id=?", id)
	return rs, result.Err
}

func GetResourceMap() ([]Resource, error) {
	rs := make([]Resource, 0)
	result := DB.Select(&rs, "select id,domain from resource")
	return rs, result.Err
}

func GetResources() ([]Resource, error) {
	rs := make([]Resource, 0)
	result := DB.Select(&rs, "select * from resource")
	return rs, result.Err
}

func GetDefaltResource() (Resource, error) {
	var resourceID int64
	var rs Resource
	err := DB.GetOne("select resource_id from defaultresource").Scan(&resourceID)
	if err != nil {
		return rs, err
	}
	result := DB.Select(&rs, "select * from resource where id=?", resourceID)
	return rs, result.Err
}

func (res *Resource) Insert() error {
	result := DB.InsertInterfaceWithID(res, "insert into resource($key) values($value)")
	if result.Err != nil {
		return result.Err
	}
	res.ID = result.LastInsertId
	return nil
}

func (res *Resource) Update() error {
	result := DB.UpdateInterface(res, "update resource set $set where id=?", res.ID)
	return result.Err
}

func DeleteResource(id interface{}) error {
	// 先要判断video里面有没有被使用过
	var count int
	err := DB.GetOne("select count(id) from video where resource_id=?", id).Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		return errors.New("存在可用数据，无法删除")
	}
	result := DB.Delete("delete from resource where id=?", id)
	return result.Err
}

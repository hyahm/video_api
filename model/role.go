package model

import (
	"api/cache"
	"database/sql"
	"encoding/json"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
)

type Role struct {
	ID       int64   `json:"id" db:"id, default"`
	Roles    []int64 `json:"roles" db:"roles"`
	Name     string  `json:"name" db:"name"`
	Remark   string  `json:"remark" db:"remark"`
	Multiple bool    `json:"multiple" db:"multiple"` // 是否允许多个项目， 发片手，接口上传的必须是单项目
}

// 要判断时候有 upload 权限，
// select id from role where id=(select role_id from users where id=1) and json_contains(roles, json_array(?));

func IsUploadRoleUser(uid int64) (bool, error) {
	var id int64
	err := DB.GetOne(`select id from role where id=(select role_id from users where id=?) 
		and json_contains(roles, json_array(?))`,
		uid, cache.UploadPermId).Scan(&id)
	return id > 0, err
}

// 获取所有管理员的role_id
func GetManagerRoleId() ([]int64, error) {
	rows, err := DB.GetRows("select id from role where json_contains(roles, json_array(?))", cache.ManagerPermId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	managerUids := make([]int64, 0)
	for rows.Next() {
		var mid int64
		err = rows.Scan(&mid)
		if err != nil {
			golog.Error(err)
			continue
		}
		managerUids = append(managerUids, mid)
	}
	return managerUids, nil
}

func IsSpiderRoleUser(uid int64) (bool, error) {
	var id int64
	err := DB.GetOne(`select id from role where id=(select role_id from users where id=?) 
		and json_contains(roles, json_array(?))`,
		uid, cache.SpiderPermId).Scan(&id)
	return id > 0, err
}

func ExsitsManager() (int64, error) {
	var id int64
	err := DB.GetOne("select id from role where json_contains(roles, json_array(?))", cache.ManagerPermId).Scan(&id)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return id, err
}

// func GetUserById(uid int64) ([]string, error) {
// 	var perm []uint8
// 	var roleId int64
// 	err := DB.GetOne("select role_id,perm from users where id=?", uid).Scan(&roleId, &perm)
// 	if err != nil {
// 		golog.Error(err)
// 		return []string{}, err
// 	}
// 	permint64 := make([]int64, 0)
// 	err = json.Unmarshal(perm, &permint64)
// 	if err != nil {
// 		golog.Error(err)
// 		return []string{}, err
// 	}
// 	return GetRoleByPerm(roleId, permint64)
// }

func GetRoleByPerm(roleId int, perm []int64) ([]string, error) {
	roles := make([]string, 0)
	rows, err := DB.GetRowsIn("select page from permission  where id in (?)", perm)
	if err != nil {
		golog.Error(err)
		return roles, err
	}
	for rows.Next() {
		var role string
		err := rows.Scan(&role)
		if err != nil {
			continue
		}
		roles = append(roles, role)
	}
	if roleId == 1 {
		roles = append(roles, "user", "project")
	}
	return roles, err
}

func (r *Role) Update() error {
	result := DB.UpdateInterface(r, "update role set $set where id=?", r.ID)
	return result.Err
}

func (r *Role) Insert() (int64, error) {
	result := DB.InsertInterfaceWithID(r, "insert into role($key) values($value)")
	return result.LastInsertId, result.Err
}

func (r *Role) Delete() error {
	result := DB.Delete("delete from role where id=?", r.ID)
	return result.Err
}

func GetAllRoleForMap() (map[int64]Role, error) {
	rows, err := DB.GetRows("select id, roles, name,remark from role")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	roles := make(map[int64]Role)
	for rows.Next() {
		role := Role{
			Roles: make([]int64, 0),
		}
		var rs []byte
		err = rows.Scan(&role.ID, &rs, &role.Name, &role.Remark)
		if err != nil {
			golog.Error(err)
			continue
		}
		json.Unmarshal(rs, &role.Roles)
		roles[role.ID] = role
	}
	return roles, nil
}

func GetAllRole(uid int64) ([]*Role, error) {
	roles := make([]*Role, 0)
	var rows *sql.Rows
	var err error
	if uid == goconfig.ReadInt64("server.adminId", 1) {
		rows, err = DB.GetRows("select id, roles, name,remark from role")
		if err != nil {
			return nil, err
		}
	} else {
		rows, err = DB.GetRows("select id, roles, name,remark from role ")
		if err != nil {
			golog.Error(err)
			return nil, err
		}
	}

	defer rows.Close()

	for rows.Next() {
		role := &Role{
			Roles: make([]int64, 0),
		}
		var rs []byte
		err = rows.Scan(&role.ID, &rs, &role.Name, &role.Remark)
		if err != nil {
			golog.Error(err)
			continue
		}
		json.Unmarshal(rs, &role.Roles)
		roles = append(roles, role)
	}
	return roles, nil
}

func CheckSpider(uid int64) (bool, error) {
	var id int64
	err := DB.GetOne("select id from role where json_contains(roles, json_array(2)) and (select id from users where id=?)", uid).Scan(&id)
	return id > 0, err
}

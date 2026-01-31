package model

import "github.com/hyahm/golog"

type Permission struct {
	ID     int64  `json:"id" db:"id,default"`
	Remark string `json:"remark" db:"remark,default"`
	Page   string `json:"page" db:"page,default"`
}

func GetAllPermission() ([]Permission, error) {
	ps := make([]Permission, 0)
	err := DB.Select(&ps, "select * from permission ").Err
	return ps, err
}

func GetManagerPermissionByUid(uid int64) ([]Permission, error) {

	ps := make([]Permission, 0)
	perms, err := GetPermByUid(uid)
	if err != nil {
		golog.Error(err)
		return ps, err
	}
	err = DB.SelectIn(&ps, "select * from permission where id in (?)", perms).Err
	return ps, err
}

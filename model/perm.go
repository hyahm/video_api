package model

import (
	"github.com/hyahm/goconfig"
)

type Perm struct {
	ID     int64  `json:"id" db:"id"`
	Remark string `json:"remark" db:"remark"`
	Page   string `json:"page" db:"page"`
}

func GetAllPerms(uid int64) ([]Perm, error) {
	perms := make([]Perm, 0)
	if goconfig.ReadInt64("server.adminId", 1) == uid {
		// 超级管理员
		result := DB.Select(&perms, "select * from perm")
		return perms, result.Err
	}
	// 普通管理员
	result := DB.Select(&perms, "select * from perm ")
	return perms, result.Err
}

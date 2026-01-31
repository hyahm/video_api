package model

import (
	"github.com/hyahm/goconfig"
)

type FtpUser struct {
	ID        int64  `json:"id" db:"id,default"`
	UID       int64  `json:"uid" db:"uid"` // 哪个用户创建的
	UserName  string `json:"user" db:"user"`
	Password  string `json:"password" db:"password"`
	FtpId     int64  `json:"ftp_id" db:"ftp_id"`               // ftp 服务器
	UserId    int64  `json:"user_id" db:"user_id"`             // ftp 挂载给哪个用户
	ProjectId int64  `json:"project_id" db:"project_id,force"` // ftp 挂载给哪个
}

func GetAllFtpUsers(uid int64) ([]FtpUser, error) {
	fus := make([]FtpUser, 0)
	if uid == goconfig.ReadInt64("server.adminId", 1) {
		result := DB.Select(&fus, "select * from ftpuser")
		return fus, result.Err
	}
	// 管理员
	uids, err := GetUserByMridAndManagerUid(uid)
	if err != nil {
		return nil, err
	}
	result := DB.SelectIn(&fus, "select * from ftpuser where uid=? or user_id in (?)", uid, uids)
	return fus, result.Err
}

func (fu *FtpUser) CreateFtpUser() error {
	result := DB.InsertInterfaceWithID(fu, "insert into ftpuser($key) values($value)")
	if result.Err != nil {
		return result.Err
	}
	fu.ID = result.LastInsertId
	return nil
}

func (fu *FtpUser) UpdateFtpUsers() (int64, error) {
	result := DB.UpdateInterface(fu, "update ftpuser set $set where id=?", fu.ID)
	return result.RowsAffected, result.Err
}

func GetFtpUserbyId(id interface{}) (FtpUser, error) {
	fu := FtpUser{}
	result := DB.Select(&fu, "select * from ftpuser where id=?", id)
	return fu, result.Err
}

func DeleteFtpUsers(id interface{}) error {
	result := DB.Delete("delete from ftpuser where id=?", id)
	return result.Err
}

// 根据ftp用户获取 所属用户
func GetUserByFtpUser(ftpname string) (string, error) {
	var user string
	err := DB.GetOne("select username from users where id=(select user_id from ftpuser where user=?)", ftpname).Scan(&user)
	return user, err
}

// 通过用户id和 ftpuser的id 获取 ftp_id
func GetFtpIdByFtpUserIdAndUserI(id, uid int64) (FtpUser, error) {
	var fu FtpUser
	result := DB.Select(&fu, "select * from ftpuser where id=? and user_id=?", id, uid)
	return fu, result.Err
}

func GetProjectByIpAndFtpUser(ip, ftpuser string) (int64, error) {
	var projectId int64
	err := DB.GetOne("select project_id from ftpuser where user=? and ftp_id=(select id from ftp_server where ip=?)",
		ftpuser, ip).Scan(&projectId)
	return projectId, err
}

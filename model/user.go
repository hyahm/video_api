package model

import (
	"api/auth"
	"api/cache"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
	"github.com/hyahm/gosql"
)

type User struct {
	ID         int64   `json:"id,omitempty" db:"id,default"`
	RoleId     int     `json:"role_id" db:"role_id"` // 角色id
	UserName   string  `json:"username,omitempty" db:"username"`
	NickName   string  `json:"nickname,omitempty" db:"nickname"`
	Password   string  `json:"password,omitempty" db:"password"`
	PwdView    string  `json:"pwd_view,omitempty" db:"pwd_view"`
	Code       string  `json:"code,omitempty" db:"code"`
	Avatar     string  `json:"avatar,omitempty" db:"avatar"`
	LoginTime  int64   `json:"login_time,omitempty" db:"login_time"`
	CreateTime int64   `json:"create_time,omitempty" db:"create_time"`
	UpdateTime int64   `json:"update_time,omitempty" db:"update_time"`
	FtpId      int64   `json:"user_cate_id,omitempty" db:"user_cate_id"` // ftp 服务器 id
	KeyName    string  `json:"key_name,omitempty" db:"key_name"`
	IV         string  `json:"iv,omitempty" db:"iv"`
	KeyUrl     string  `json:"key_url,omitempty" db:"key_url"`
	Token      string  `json:"token,omitempty" db:"token"`
	PostUrl    string  `json:"post_url,omitempty" db:"post_url"`
	MasterId   int64   `json:"master_id,omitempty" db:"master_id"`
	CreateId   int64   `json:"create_id,omitempty" db:"create_id"` // 管理员创建的id （包括管理员和超级管理员）
	Chats      []int64 `json:"chats,omitempty" db:"chats"`         // 聊天组
	Friends    []int64 `json:"friends,omitempty" db:"friends"`     // 好友组
	Perm       []int64 `json:"perm" db:"perm"`
	Coin       int     `json:"coin" db:"coin,counter"`
}

func GetUserById(id interface{}) (*User, error) {
	user := &User{}
	result := DB.Select(user, "select * from users where id=?", id)
	return user, result.Err
}
func GetAllUserInfo() ([]User, error) {
	users := make([]User, 0)
	result := DB.Select(&users, "select id,nickname,avatar from users")
	return users, result.Err
}

func GetManagerId(id interface{}) (int64, error) {
	var managerid int64
	err := DB.GetOne("select create_id from users where id=?", id).Scan(&managerid)
	return managerid, err
}

func SetManagerId(id, mid interface{}) error {
	result := DB.Update("update users set create_id=? where id=?", mid, id)
	return result.Err
}

func GetPermByUid(uid int64) ([]int64, error) {
	var perm []byte
	perms := make([]int64, 0)
	err := DB.GetOne("select perm from users where id=?", uid).Scan(&perm)
	if err != nil {
		golog.Error(err)
		return perms, err
	}

	err = json.Unmarshal(perm, &perms)
	return perms, err
}

func DeleteUser(uid, id interface{}) (err error) {
	// 如果是超级管理员，直接删除
	if uid == goconfig.ReadInt64("server.adminId", 1) {
		DB.Delete("delete from users where id=?", id)
		return
	} else {
		// 管理员， 判断
		DB.Delete("delete from users where id=?  and create_id=?", id, uid)
		return
	}
}

// 获取普通管理员能管理的所有用户
func GetUserByMridAndManagerUid(uid interface{}) ([]int64, error) {
	rows, err := DB.GetRows("select id from users where create_id=? or id=?", uid, uid)
	if err != nil {
		golog.Error(err)
		return nil, err
	}
	defer rows.Close()
	uids := make([]int64, 0)
	for rows.Next() {
		var id int64
		err = rows.Scan(&id)
		if err != nil {
			golog.Error(err)
			continue
		}
		uids = append(uids, id)
	}
	return uids, nil
}

func GetAllManagerIds() ([]int64, error) {

	rows, err := DB.GetRows("select id from users where role_id=1")
	if err != nil {
		golog.Error(err)
		return nil, err
	}
	defer rows.Close()
	uids := make([]int64, 0)
	for rows.Next() {
		var id int64
		err = rows.Scan(&id)
		if err != nil {
			golog.Error(err)
			continue
		}
		uids = append(uids, id)
	}
	return uids, nil
}

// 判断是否有权限
func HaveUpdateCategoryPermission(uid interface{}) error {
	var id int64
	return DB.GetOne("select id from category where uid=? or json_contains(uids, json_array(?))", uid, uid).Scan(&id)
}

// 获取管理员能管理的用户id
func GetManagerUser(id interface{}) ([]int64, error) {
	rows, err := DB.GetRows("select id from users where create_id=? or id=?", id, id)
	if err != nil {
		return nil, err
	}

	defer rows.Close()
	ids := make([]int64, 0)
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

func (user *User) Insert() error {
	result := DB.InsertInterfaceWithoutID(user, "insert into users($key) values($value)")
	return result.Err
}
func (user *User) Update() error {
	result := DB.UpdateInterface(user, "update users set $set where id=?", user.ID)
	return result.Err
}

func (user *User) GetProfile() error {
	return DB.GetOne("select username,token,post_url,coin from users where id=?", user.ID).Scan(
		&user.UserName, &user.Token, &user.PostUrl, &user.Coin,
	)
}

// 判断用户是都是审核用户
func IsUploadAudit(id int64) (bool, error) {
	var count int
	// 有点复杂
	// 先找到有upload的角色组

	rows, err := DB.GetRows("select id from role where json_contains(roles, json_array(?))", cache.UPLOAD)
	if err != nil {
		golog.Error(err)
		return false, err
	}
	rids := make([]int64, 0)
	for rows.Next() {
		var rid int64
		err = rows.Scan(&rid)
		if err != nil {
			continue
		}
		rids = append(rids, rid)
	}

	err = DB.GetOneIn("select count(id) from users where id=? and role_id in (?)", id, rids).Scan(&count)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (user *User) NewToken() *auth.Token {
	// 设置过去时间一个星期
	return &auth.Token{
		UID:      user.ID,
		UserName: user.UserName,
		NickName: user.NickName,
		Avatar:   user.Avatar,
		Exp:      time.Now().Add(goconfig.ReadDuration("jwt.expirontion", time.Hour*24*7)).Unix(),
	}
}

// 如果mrid >0. 说明是管理员
func CheckIsManager(uid int64) (int64, error) {
	var id int64
	err := DB.GetOne(
		"select id from role where id= (select role_id from users where id=?) and json_contains(roles, json_array(?))",
		uid, cache.ManagerPermId).Scan(&id)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, nil
		}
		return 0, err
	}
	return id, nil
}

func GetAllUsers(uid int64) ([]*User, error) {
	users := make([]*User, 0)
	var result gosql.Result
	if uid != goconfig.ReadInt64("server.adminId", 1) {
		result = DB.Select(&users,
			"select * from users where id<>? and create_id=? and id<>?",
			uid, uid, goconfig.ReadInt64("server.adminId", 1))
	} else {
		result = DB.Select(&users,
			"select * from users where id<>?",
			uid)
	}

	return users, result.Err
}

// 接受管理员的role_id
func GetManagerKeyName() ([]KeyName, error) {
	// 获取所有管理员的roleid
	mrids, err := GetManagerRoleId()
	if err != nil {
		return nil, err
	}
	kns := make([]KeyName, 0)
	rows, err := DB.GetRowsIn("select id, username from users where role_id in (?)", mrids)
	if err != nil {
		golog.Error(err)
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		kn := KeyName{}
		err = rows.Scan(&kn.ID, &kn.Name)
		if err != nil {
			continue
		}
		kns = append(kns, kn)
	}
	return kns, nil
}

// 获取管理员的所属用户keyname
func GetManagerUsersKeyName(uid int64) ([]KeyName, error) {
	kns := make([]KeyName, 0)
	rows, err := DB.GetRows("select id, username from users where create_id=?", uid)
	if err != nil {
		golog.Error(err)
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		kn := KeyName{}
		err = rows.Scan(&kn.ID, &kn.Name)
		if err != nil {
			continue
		}
		kns = append(kns, kn)
	}
	return kns, nil
}

func GetPostUrlById(id interface{}) string {
	var posturl string
	err := DB.GetOne("select post_url from users where id=?", id).Scan(&posturl)
	if err != nil {
		golog.Error(err)
		return ""
	}
	return posturl
}

func GetUserIdByUsername(username string) (int64, error) {
	// user := User{}
	// 查询用户id
	var uid int64
	err := DB.GetOne("select id from users where username=?", username).Scan(&uid)
	// err := DB.Select(&user, "select id from users where username=?", username)
	if err != nil {
		return 0, err
	}
	return uid, err
}

func GetUsernameById(id int64) (string, error) {
	// user := User{}
	// 查询用户id
	var username string
	err := DB.GetOne("select username from users where id=?", id).Scan(&username)
	// err := DB.Select(&user, "select id from users where username=?", username)
	if err != nil {
		return "", err
	}
	return username, err
}

func (u *User) GetUserById() error {
	// 查询用户id
	result := DB.Select(&u, "select *  from users where id=?", u.ID)
	return result.Err
}

func (u *User) GetCode() error {
	// 查询用户id
	golog.Info(u.ID)
	return DB.GetOne("select code  from users where id=?", u.ID).Scan(&u.Code)
}

func (u *User) GetFtp() error {
	// 查询用户id
	return DB.GetOne("select user_cate_id  from users where id=?", u.ID).Scan(&u.FtpId)
}

type RequestUser struct {
	UserName string `json:"username"`
	Password string `json:"password"`
}

func (ru *RequestUser) NewUser() (*User, error) {
	u := &User{}
	result := DB.Select(u, "select * from users where username=?", ru.UserName)
	encryptPassword := auth.EncryptPassword(ru.Password, u.Code)
	if result.Err == sql.ErrNoRows || encryptPassword != u.Password {
		return nil, errors.New("账号或密码错误")
	}
	if result.Err != nil {
		golog.Error(result.Err)
		return nil, result.Err
	}
	return u, nil
}

func (user *User) GetUserByUsername(username string) error {
	return DB.GetOne("select iv,key_name,key_url from users where username=?", username).Scan(
		&user.IV, &user.KeyName, &user.KeyUrl,
	)
}

func AddFriendIfNotExsit(uid, friend int64) error {
	var friends []byte
	err := DB.GetOne("select friends from users where id=? and json_contains(friends, json_array(?))", uid, friend).Scan(&friends)
	if err != nil {
		if err == sql.ErrNoRows {
			// 如果不存在好友，就添加好友
			user := User{
				ID:      uid,
				Friends: make([]int64, 0),
			}
			json.Unmarshal(friends, &user.Friends)
			user.Friends = append(user.Friends, friend)
			result := DB.UpdateInterface(user, "update users set $set where id=?", uid)
			return result.Err
		} else {
			golog.Error(err)
			return err
		}
	}
	return nil
}

func GetUidByTokenAndUserName(token, username string) (int64, error) {
	var uid int64
	err := DB.GetOne("select id  from users where token=? and username=?", token, username).Scan(&uid)
	return uid, err
}

func GetUidByToken(token string) (int64, error) {
	var uid int64
	err := DB.GetOne("select id  from users where token=?", token).Scan(&uid)
	return uid, err
}

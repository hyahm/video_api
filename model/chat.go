package model

import (
	"encoding/json"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
)

// 回复的

type Message struct {
	ID        int64  `json:"id" db:"id,default"`         // 消息id
	ReceiveId int64  `json:"receive_id" db:"receive_id"` // 接收着id， 正值是用户， 负值是组
	SendId    int64  `json:"send_id" db:"send_id"`       // 发送者id
	Context   string `json:"context" db:"context"`       // 消息内容
	SendTime  int64  `json:"send_time" db:"send_time"`   // 发送时间
	Nickname  string `json:"nickname" `                  // 昵称，占位用
	Avatar    string `json:"avatar" `                    // 头像，占位用
}

func (msg *Message) Insert() error {
	result := DB.InsertInterfaceWithID(msg, "insert into message($key) values($value)")
	if result.Err != nil {
		return result.Err
	}
	msg.ID = result.LastInsertId
	return nil
}

// 获取跟自己有关的消息
func GetMyMessage(uid int64, chats []int64) ([]*Message, error) {
	mesgs := make([]*Message, 0)
	result := DB.SelectIn(&mesgs, "select * from  message where send_id=? or receive_id=? or receive_id in (?)", uid, uid, chats)
	if result.Err != nil {
		return nil, result.Err
	}
	userinfo, err := GetAllUserInfo()
	if err != nil {
		return nil, err
	}
	usermap := make(map[int64]User)
	for _, v := range userinfo {
		usermap[v.ID] = v
	}
	for i := range mesgs {
		if v, ok := usermap[mesgs[i].SendId]; ok {
			mesgs[i].Nickname = v.NickName
			mesgs[i].Avatar = v.Avatar
		} else {
			// 通知频道
		}
	}
	return mesgs, nil
}

// 项目目前只有2个固定的chat
// 一个是全局的通知，  一个是客服

type Chat struct {
	ID       int64   `json:"id" db:"id,default"`     // 组id
	UID      int64   `json:"uid" db:"uid"`           // 组的创建者
	Members  []int64 `json:"members" db:"members"`   // 有哪些成员   如果是空的，那么就是包含所有成员
	Avatar   string  `json:"avatar" db:"avatar"`     // 组的封面图
	NickName string  `json:"nickname" db:"nickname"` // 组的名称
}

func GetChat() ([]Chat, error) {
	chats := make([]Chat, 0)
	result := DB.SelectIn(&chats, "select * from chat where id=1")
	return chats, result.Err
}

// 管理员才会有
func GetMessageChat(uid int64) ([]User, error) {
	users := make([]User, 0)
	// 如果是管理员的话， 还要获取到联系的人
	var friends []byte
	err := DB.GetOne("select friends from users where id=?", uid).Scan(&friends)
	if err != nil {
		golog.Error(err)
		return nil, err
	}
	var fids []int64
	err = json.Unmarshal(friends, &fids)
	if err != nil {
		golog.Error(err)
		return nil, err
	}
	result := DB.SelectIn(&users, "select * from users where id in (?) and id<>?", fids, uid)
	return users, result.Err

}

func GetServiceChat() (User, error) {
	user := User{}
	result := DB.Select(&user, "select * from users where id=?", goconfig.ReadInt64("server.adminId", 1))
	return user, result.Err
}

package chat

import (
	"api/auth"
	"api/model"
	"api/resp"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

// 保存已经存在的websocket 连接， 有数据进行同步就行了
// 用户是正的， 组是负值
var connChat map[int64]*xmux.BaseWs
var connLock sync.RWMutex

// 接收信息
var msg chan model.Message

func init() {
	msg = make(chan model.Message, 100)
	connChat = make(map[int64]*xmux.BaseWs)
	connLock = sync.RWMutex{}
}

// func GetChat(w http.ResponseWriter, r *http.Request) {
// 	uid := xmux.GetInstance(r).Get("uid").(int64)
// 	golog.Info(uid)
// }

// 回复消息
func ReceiveMsg() {
	for {
		select {
		case m := <-msg:
			// 查数据库找到发送者信息
			user, err := model.GetUserById(m.SendId)
			if err != nil {
				golog.Error(err)
				continue
			}
			m.Nickname = user.NickName
			m.Avatar = user.Avatar
			ctx, err := json.Marshal(m)
			if err != nil {
				golog.Error("error message")
				continue
			}
			// 发给某个用户的
			if m.ReceiveId >= 0 {
				// 如果发送者不是自己的好友，那么就更新加上
				if m.ReceiveId == goconfig.ReadInt64("server.adminId", 1) {
					err := model.AddFriendIfNotExsit(m.ReceiveId, m.SendId)
					if err != nil {
						golog.Error(err)
					}
				}

				connLock.RLock()
				if _, ok := connChat[m.ReceiveId]; ok {
					connChat[m.ReceiveId].SendMessage(ctx, xmux.TypeMsg)
				}
				connLock.RUnlock()
				// 如果不存在就当消费掉了
			} else {
				// 因为不存在成员功能，所以发给组，  目前的组是所有用户
				connLock.RLock()
				for uid, conn := range connChat {
					// 排除发送者
					if m.SendId == uid {
						continue
					}
					conn.SendMessage(ctx, xmux.TypeMsg)
				}
				connLock.RUnlock()
			}

		}
	}
}

func WS(w http.ResponseWriter, r *http.Request) {
	token := r.FormValue("token")
	t := auth.Token{}
	err := t.CheckJwt(token)
	if err != nil {
		w.Write(resp.ErrorE(err))
		return
	}
	ws, err := xmux.UpgradeWebSocket(w, r)
	if err != nil {
		w.Write(resp.ErrorE(err))
		return
	}
	connLock.Lock()
	// 如果存在的话，就删除之前的
	delete(connChat, t.UID)
	connChat[t.UID] = ws
	connLock.Unlock()
	for {
		checkConnect(ws, t.UID)
		// 没10秒检查一次连接
		time.Sleep(time.Second * 10)
	}
}

func checkConnect(ws *xmux.BaseWs, id int64) {
	connLock.RLock()
	defer connLock.RUnlock()
	if _, ok := connChat[id]; !ok {
		ws.Close()
		return
	}
}

// 发送消息
func Message(w http.ResponseWriter, r *http.Request) {
	message := xmux.GetInstance(r).Data.(*model.Message)

	message.SendTime = time.Now().Unix()
	// 将数据插入数据库， 并丢给msg
	err := message.Insert()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}

	msg <- *message
	res := resp.Response{
		ID: message.ID,
	}
	w.Write(res.Marshal())
}

type ChatsId struct {
	ChatsId []int64 `json:"chat_ids"`
}

func GetMessage(w http.ResponseWriter, r *http.Request) {
	uid := xmux.GetInstance(r).Get("uid").(int64)
	chats := xmux.GetInstance(r).Data.(*ChatsId)
	messages, err := model.GetMyMessage(uid, chats.ChatsId)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	res := resp.Response{
		Data: messages,
	}
	w.Write(res.Marshal())
}

// 返回的聊天组信息
type ResponseChat struct {
	ID       int64   `json:"id"`       // 组id
	UID      int64   `json:"uid"`      // 组的创建者  正值是用户， 负值是组
	Members  []int64 `json:"members"`  // 有哪些成员   如果是空的，那么就是包含所有成员
	Avatar   string  `json:"avatar"`   // 组的封面图
	NickName string  `json:"nickname"` // 组的名称
}

// 获取所有好友或所属组， 目前的组只有一个， 不支持创建， id为1， 但是拿到的必须是-1
func GetChats(w http.ResponseWriter, r *http.Request) {
	uid := xmux.GetInstance(r).Get("uid").(int64)
	// 直接拿到一个组

	// 将数据插入数据库， 并丢给msg
	rcs := make([]ResponseChat, 0)
	chats, err := model.GetChat()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	for _, chat := range chats {
		rc := ResponseChat{
			ID:       chat.ID * -1,
			UID:      chat.UID,
			Members:  chat.Members,
			Avatar:   chat.Avatar,
			NickName: chat.NickName,
		}
		rcs = append(rcs, rc)
	}

	// 拿到好友
	users, err := model.GetMessageChat(uid)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	for _, user := range users {
		rc := ResponseChat{
			ID:       user.ID,
			UID:      user.ID,
			Members:  make([]int64, 0),
			Avatar:   user.Avatar,
			NickName: user.NickName,
		}
		rcs = append(rcs, rc)
	}

	res := resp.Response{
		Data: rcs,
	}
	w.Write(res.Marshal())
}

package resp

import (
	"encoding/json"
	"fmt"

	"github.com/hyahm/golog"
)

type Response struct {
	ID          int64       `json:"id,omitempty"`
	Code        int         `json:"code"`
	Msg         string      `json:"msg,omitempty"`
	Data        interface{} `json:"data,omitempty"`
	Page        int         `json:"page,omitempty"`
	Count       int         `json:"count"`
	Token       string      `json:"token,omitempty"`
	Uids        []int64     `json:"uids,omitempty"`
	UserName    string      `json:"user,omitempty"`    // 用户
	ProjectName string      `json:"project,omitempty"` // 项目目录
	Index       int         `json:"index"`             // 首页获取数据的使用用到
	IsAdmin     bool        `json:"isadmin,omitempty"` // 用来标记是超级管理员还是管理员还是普通用户
}

func (resp *Response) Marshal() []byte {
	send, err := json.Marshal(resp)
	if err != nil {
		golog.Error(err)
	}
	return send
}

func (resp *Response) Error(msg string) []byte {
	resp.Code = 1
	resp.Msg = msg
	return resp.Marshal()
}

func (resp *Response) TokenError() []byte {
	resp.Code = -1
	resp.Msg = "token错误或过期"
	return resp.Marshal()
}

func (resp *Response) ErrorE(err error) []byte {
	return resp.Error(err.Error())
}

func Error(msg string) []byte {
	return []byte(fmt.Sprintf(`{"code": 1, "msg": "%v"}`, msg))
}

func ErrorE(err error) []byte {
	return []byte(fmt.Sprintf(`{"code": 1, "msg": "%v"}`, err))
}

func ErrorTokenExpiredE(err error) []byte {
	return []byte(fmt.Sprintf(`{"code": -1, "msg": "%v"}`, err))
}

func ErrorNoPermission() []byte {
	return []byte(`{"code": 1, "msg": "no permission"}`)
}

func Sucess() []byte {
	return []byte(`{"code": 0, "msg": "success"}`)
}

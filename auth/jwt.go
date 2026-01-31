package auth

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
)

var ErrToken = errors.New("jwt token error")
var ErrTokenExpired = errors.New("jwt token expired")

// 使用jwt 认证
const header = `{'typ': 'JWT', 
'alg': 'HS256'
}`

type Token struct {
	UID      int64  `json:"id"`
	NickName string `json:"nickname"`
	UserName string `json:"username"`
	Avatar   string `json:"avatar"`
	Exp      int64  `json:"exp"`
	RoleId   int    `json:"role_id"` // 0: 普通用户  1： 超级管理员  2: 管理员
}

// 创建jwt
func (tk *Token) MakeJwt() string {

	payload, err := json.Marshal(tk)
	if err != nil {
		golog.Error(err)
	}

	s := base64.StdEncoding.EncodeToString([]byte(header))
	p := base64.StdEncoding.EncodeToString([]byte(payload))
	pre := s + "." + p
	token := pre + "." + getHc(pre)
	return token
}

// 获取hc
func getHc(b string) string {
	h := hmac.New(sha256.New, []byte(goconfig.ReadString("jwt.salt")))
	io.WriteString(h, b)
	return fmt.Sprintf("%x", h.Sum(nil))
}

// 检查jwt
func (t *Token) CheckJwt(jwt string) error {
	js := strings.Split(jwt, ".")
	if len(js) < 3 {
		return errors.New("invalid jwt")
	}
	b, err := base64.StdEncoding.DecodeString(js[1])
	if err != nil {
		return err
	}

	err = json.NewDecoder(bytes.NewReader(b)).Decode(t)
	if err != nil {
		return err
	}

	if t.Exp < time.Now().Unix() {
		golog.Error("token 过期")
		return ErrTokenExpired
	}
	// 检查过期时间
	pre := js[0] + "." + js[1]
	if getHc(pre) == js[2] {
		return nil
	}
	return ErrToken
}

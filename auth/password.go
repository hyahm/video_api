package auth

import (
	"crypto/md5"
	"fmt"
	"io"
)

// 密码加密, hugo的加密方法

func EncryptPassword(password, code string) string {
	// 先md5加密
	m := md5.New()
	io.WriteString(m, code+password)
	return fmt.Sprintf("%x", m.Sum(nil))
}

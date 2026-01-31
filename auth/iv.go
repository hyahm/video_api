package auth

import (
	"crypto/sha1"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"time"

	"github.com/hyahm/goconfig"
)

// 创建加密文件， 参数1是 iv的值，  参数2 是加密文件的名字
func MakeIv() (string, string, error) {
	goconfig.InitConf("kaisa.ini")
	s := sha1.New()
	mm := fmt.Sprintf("%d.text", time.Now().UnixNano())
	io.WriteString(s, mm)
	iv := fmt.Sprintf("%x", s.Sum(nil))
	// 生成16进制文件
	content := make([]byte, 16)
	for i := 0; i < 16; i++ {
		time.Sleep(time.Microsecond * 1)
		rand.Seed(time.Now().UnixNano())
		content[i] = byte(rand.Intn(235) + 15)
	}
	err := os.MkdirAll("iv", 0755)
	if err != nil {
		return "", "", err
	}
	f, err := os.OpenFile(
		filepath.Join("iv", mm),
		os.O_CREATE|os.O_WRONLY, 0644,
	)
	if err != nil {
		return "", "", err
	}
	defer f.Close()
	f.Write(content)

	return iv, mm, nil
}

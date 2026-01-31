package pkg

import (
	"crypto/md5"
	"encoding/base64"
	"fmt"
	"math/rand"
	"strconv"
	"time"
)

// openssl rand 16 转 base64
func Rand16() string {
	l := make([]byte, 16)
	for i := 0; i < 16; i++ {
		rand.Seed(time.Now().UnixNano())
		x := rand.Int31n(256)
		l[i] = byte(x)
		time.Sleep(time.Microsecond * 1)
	}

	return base64.StdEncoding.EncodeToString(l)
}

// openssl rand -hex 16
func Rand16Hex() string {
	m := md5.New()
	m.Write([]byte(strconv.Itoa(time.Now().Nanosecond())))
	return fmt.Sprintf("%x", m.Sum(nil))
}

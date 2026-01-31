package module

import (
	"api/auth"
	"fmt"
)

// 这里都是中间件提前返回的错误信息
func AuthFailed() []byte {
	r := fmt.Sprintf(`{"code":-1, "msg": "%s"}`, auth.ErrToken.Error())
	return []byte(r)
}

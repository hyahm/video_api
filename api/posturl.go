package api

import (
	"api/model"
	"api/resp"
	"fmt"
	"net/http"

	"github.com/hyahm/xmux"
)

func GetPostUrl(w http.ResponseWriter, r *http.Request) {
	id := xmux.Var(r)["id"]
	posturl := model.GetPostUrlById(id)
	if posturl == "" {
		w.Write(resp.Error("not found posturl"))
		return
	}
	w.Write([]byte(fmt.Sprintf(`{"code": 0, "post_url": "%s"}`, posturl)))
}

package rule

import (
	"api/model"
	"api/resp"
	"net/http"
	"strconv"

	"github.com/hyahm/xmux"
)

func Delete(w http.ResponseWriter, r *http.Request) {
	id := xmux.Var(r)["id"]
	id64, _ := strconv.ParseInt(id, 10, 64)
	rule := model.NewRule{
		ID: id64,
	}
	_, err := rule.Delete()
	if err != nil {
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write(resp.Sucess())
}

package role

import (
	"api/model"
	"api/resp"
	"encoding/json"
	"net/http"

	"github.com/hyahm/golog"
)

type ResponsePages struct {
	Code  int            `json:"code"`
	Msg   string         `json:"msg"`
	Pages []*model.Pages `json:"pages"`
}

func Default(w http.ResponseWriter, r *http.Request) {

	rr := &ResponsePages{}
	var err error
	rr.Pages, err = model.GetAllPages()
	if err != nil {
		w.Write(resp.ErrorE(err))
		return
	}
	send, err := json.Marshal(rr)
	if err != nil {
		golog.Error(err)
	}
	w.Write(send)
}

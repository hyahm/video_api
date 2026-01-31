package rule

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func Create(w http.ResponseWriter, r *http.Request) {
	uid := xmux.GetInstance(r).Get("uid").(int64)
	rr := xmux.GetInstance(r).Data.(*model.NewRule)
	rr.UID = uid

	if rr.ID > 0 {
		err := rr.Update()
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}
	} else {
		err := rr.Insert()
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}
	}

	w.Write(resp.Sucess())
}

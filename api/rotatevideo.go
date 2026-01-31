package api

import (
	"api/queue"
	"api/resp"
	"net/http"

	"github.com/hyahm/xmux"
)

func RotateVideo(w http.ResponseWriter, r *http.Request) {
	rr := xmux.GetInstance(r).Data.(*queue.RequestRotate)
	err := rr.AddRotate()
	if err != nil {
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write(resp.Sucess())
}

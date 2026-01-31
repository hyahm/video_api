package video

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/xmux"
)

type ReqeustShelves struct {
	Shelves bool  `json:"shelves"`
	ID      int64 `json:"id"`
}

func VideoShelves(w http.ResponseWriter, r *http.Request) {
	rs := xmux.GetInstance(r).Data.(*ReqeustShelves)
	uid := xmux.GetInstance(r).Get("uid").(int64)
	video := &model.Video{
		ID:      rs.ID,
		Shelves: rs.Shelves,
		UID:     uid,
	}
	if uid == goconfig.ReadInt64("server.adminId", 1) {
		err := video.Update()
		if err != nil {
			w.Write(resp.ErrorE(err))
			return
		}
	} else {
		err := video.UpdateByUid()
		if err != nil {
			w.Write(resp.ErrorE(err))
			return
		}
	}

	w.Write(resp.Sucess())
}

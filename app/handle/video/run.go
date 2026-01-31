package video

import (
	"api/model"
	"api/queue"
	"api/resp"
	"net/http"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func DeleteRun(w http.ResponseWriter, r *http.Request) {
	// 删除正在处理的视频, 删除前需要判断是在再处理中， 如果不在处理中就提示不在处理中
	// "{\"filename\": \"1271688848141971638.json\", \"user\": \"shenhe\"}"
	uid := xmux.GetInstance(r).Get("uid").(int64)
	if uid != goconfig.ReadInt64("server.adminId", 1) {
		w.Write(resp.Error("no permission"))
		return
	}
	id := xmux.Var(r)["id"]
	// 如果在处理中， 那么添加到删除的smembers里面， 每个执行器处理前都要判断是否在这个删除器里面
	video := &model.Video{}
	err := video.GetVideoById(id)
	if err != nil {
		golog.Error(err)
		w.Write(resp.Error("找不到对应的值"))
		return
	}

	// 插入到 pool 中
	err = queue.AddDeleteRun(video.Name)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write(resp.Sucess())
	// 如果在里面就删除， 否则就处理
}

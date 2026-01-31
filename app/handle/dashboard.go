package handle

import (
	"api/model"
	"api/resp"
	"database/sql"
	"net/http"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

type RequestDashBoard struct {
	// 应该只需要传给我一个多少天的数据就可以了
	Start int64 `json:"start"`
	Index int   `json:"index"`
}

func DashBoard(w http.ResponseWriter, r *http.Request) {
	rdb := xmux.GetInstance(r).Data.(*RequestDashBoard)
	uid := xmux.GetInstance(r).Get("uid").(int64)

	// 最好返回一个map
	res := &resp.Response{
		Index: rdb.Index,
	}
	data, err := model.GetDashBoard(uid, rdb.Start)
	if err != nil {
		if err != sql.ErrNoRows {
			golog.Error(err)
		}

		w.Write(res.Marshal())
		return
	}
	res.Data = data
	w.Write(res.Marshal())
}

func UploadCountFailed(w http.ResponseWriter, r *http.Request) {
	rdb := xmux.GetInstance(r).Data.(*RequestDashBoard)
	uid := xmux.GetInstance(r).Get("uid").(int64)
	statistics := make([]model.Statistics, 0)
	if uid == goconfig.ReadInt64("server.adminId", 1) {
		managers, err := model.GetAllManagerIds()
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}

		for _, managerid := range managers {
			uids, err := model.GetManagerUser(managerid)
			if err != nil {
				continue
			}

			count, _ := model.GetUploadFailedCount(uids, rdb.Start)
			statistics = append(statistics, model.Statistics{
				Uid:   managerid,
				Count: count,
			})

		}
	} else {
		uids, err := model.GetManagerUser(uid)
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}

		count, _ := model.GetUploadFailedCount(uids, rdb.Start)
		statistics = append(statistics, model.Statistics{
			Uid:   uid,
			Count: count,
		})
	}
	res := resp.Response{
		Index: rdb.Index,
	}

	res.Data = statistics
	w.Write(res.Marshal())
}

func UploadCountSuccess(w http.ResponseWriter, r *http.Request) {
	rdb := xmux.GetInstance(r).Data.(*RequestDashBoard)
	uid := xmux.GetInstance(r).Get("uid").(int64)
	statistics := make([]model.Statistics, 0)
	if uid == goconfig.ReadInt64("server.adminId", 1) {
		managers, err := model.GetAllManagerIds()
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}

		for _, managerid := range managers {
			uids, err := model.GetManagerUser(managerid)
			if err != nil {
				continue
			}

			count, _ := model.GetUploadSuccessCount(uids, rdb.Start)
			statistics = append(statistics, model.Statistics{
				Uid:   managerid,
				Count: count,
			})

		}
	} else {
		uids, err := model.GetManagerUser(uid)
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}

		count, _ := model.GetUploadSuccessCount(uids, rdb.Start)
		statistics = append(statistics, model.Statistics{
			Uid:   uid,
			Count: count,
		})
	}
	res := resp.Response{
		Index: rdb.Index,
	}

	res.Data = statistics
	w.Write(res.Marshal())
}

func FtpCountFailed(w http.ResponseWriter, r *http.Request) {
	rdb := xmux.GetInstance(r).Data.(*RequestDashBoard)
	uid := xmux.GetInstance(r).Get("uid").(int64)
	statistics := make([]model.Statistics, 0)
	if uid == goconfig.ReadInt64("server.adminId", 1) {
		managers, err := model.GetAllManagerIds()
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}

		for _, managerid := range managers {
			uids, err := model.GetManagerUser(managerid)
			if err != nil {
				continue
			}

			count, _ := model.GetFtpFailedCount(uids, rdb.Start)
			statistics = append(statistics, model.Statistics{
				Uid:   managerid,
				Count: count,
			})

		}
	} else {
		uids, err := model.GetManagerUser(uid)
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}

		count, _ := model.GetFtpFailedCount(uids, rdb.Start)
		statistics = append(statistics, model.Statistics{
			Uid:   uid,
			Count: count,
		})
	}
	res := resp.Response{
		Index: rdb.Index,
	}

	res.Data = statistics
	w.Write(res.Marshal())
}

func FtpCountSuccess(w http.ResponseWriter, r *http.Request) {
	rdb := xmux.GetInstance(r).Data.(*RequestDashBoard)
	uid := xmux.GetInstance(r).Get("uid").(int64)
	statistics := make([]model.Statistics, 0)
	if uid == goconfig.ReadInt64("server.adminId", 1) {
		managers, err := model.GetAllManagerIds()
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}

		for _, managerid := range managers {
			uids, err := model.GetManagerUser(managerid)
			if err != nil {
				continue
			}

			count, _ := model.GetFtpSuccessCount(uids, rdb.Start)
			statistics = append(statistics, model.Statistics{
				Uid:   managerid,
				Count: count,
			})

		}
	} else {
		uids, err := model.GetManagerUser(uid)
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}

		count, _ := model.GetFtpSuccessCount(uids, rdb.Start)
		statistics = append(statistics, model.Statistics{
			Uid:   uid,
			Count: count,
		})
	}
	res := resp.Response{
		Index: rdb.Index,
	}

	res.Data = statistics
	w.Write(res.Marshal())
}

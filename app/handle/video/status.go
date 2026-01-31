package video

import (
	"api/model"
	"api/resp"
	"database/sql"
	"net/http"
	"time"

	"github.com/hyahm/golog"
	"github.com/hyahm/gosql"
	"github.com/hyahm/xmux"
)

// 请求更新状态的参数, 4个参数确定唯一值
type RequestStatus struct {
	Identifier string `json:"identifier"`
	UserName   string `json:"user"`
	Rulename   string `json:"rulename"`
	Num        int    `json:"num"` // 大于0就使用这个值， 否则就使用program
	Program    string `json:"program"`
	Status     int    `json:"status"`
	Msg        string `json:"msg"`
}

func (rs *RequestStatus) Update() error {
	// 修改状态
	video, err := model.GetIDByIdentifierUserRule(rs.UserName, rs.Rulename, rs.Identifier)
	if err != nil {
		golog.Error(err)
		return err
	}
	var result gosql.Result
	// num大于0就使用这个值， 否则就使用program
	if rs.Num > 0 {
		result = model.DB.Update("update episode set status=?, message=? where video_id=? and num=?", rs.Status, rs.Msg, video.ID, rs.Num)
	} else {
		result = model.DB.Update("update episode set status=?, message=? where video_id=? and program=?", rs.Status, rs.Msg, video.ID, rs.Program)
	}
	if err == sql.ErrNoRows {
		err = nil
		result = model.DB.Insert("insert into episode(create_time, num, video_id, program) values(?,?,?,?)", time.Now().Unix(), rs.Num, video.ID, rs.Program)
	}
	return result.Err
}

func VideoStatusUpdate(w http.ResponseWriter, r *http.Request) {
	rs := xmux.GetInstance(r).Data.(*RequestStatus)
	if rs.Identifier == "" {
		w.Write(resp.Error("identifier is empty"))
		return
	}
	if rs.UserName == "" {
		w.Write(resp.Error("user is empty"))
		return
	}
	err := rs.Update()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write(resp.Sucess())
}

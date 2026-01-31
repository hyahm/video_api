package model

import (
	"api/resp"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

type Upload struct {
	ID         int64   `json:"id" db:"id,default"`
	Identifier string  `json:"identifier" db:"identifier"`
	Title      string  `json:"title" db:"title"`
	Cat        int64   `json:"cat" db:"cat"`
	Subcate    []int64 `json:"subcate" db:"subcate"`
	UserId     int64   `json:"user_id" db:"uid"`
	UpdateTime int64   `json:"update_time" db:"update_time"`
	VideoUrl   string  `json:"video_url" db:"video_url"`
	ImageUrl   string  `json:"image_url" db:"image_url"`
	Actor      string  `json:"actor" db:"actor"`
	Rule       int64   `json:"rule" db:"rule"`
	IsForce    bool    `json:"is_force" db:"is_force"`
	Status     int     `json:"status" db:"status"`
	Created    int64   `json:"created" db:"created"`
	FtpId      int64   `json:"ftp_id" db:"ftp_id"`
	PlayDomain string  `json:"play_domain" db:"play_domain"`
	Typ        int     `json:"typ" db:"typ"`
	RuleName   string  `json:"rule_name,omitempty"` // 只是为了传递数据
}

// 统计时间内审核失败的个数
func GetUploadFailedCount(uids []int64, start int64) (int, error) {
	var count int
	err := DB.GetOneIn("select count(id) from audio_upload where uid in (?) and status=4 and created between ? and ?", uids, start, start+86400).Scan(&count)
	return count, err
}

func GetAuditCount(uid, start int64) (int, error) {
	var count int
	err := DB.GetOne("select count(id) from audio_upload where created between ? and ?", start, start+86400).Scan(&count)
	return count, err
}

// 1: 审核通过  4: 审核失败
func (up *Upload) AuditFailed() error {
	result := DB.Update("update audio_upload set status=4 where id=?", up.ID)
	return result.Err
}

func (up *Upload) Delete() error {
	result := DB.Update("delete from audio_upload where id=?", up.ID)
	return result.Err
}

func (up *Upload) Insert() error {
	result := DB.InsertInterfaceWithoutID(up, "insert into audio_upload($key) values($value)")
	return result.Err
}

func (up *Upload) GetUploadById(id interface{}) error {
	result := DB.Select(&up, "select * from audio_upload where id=?", id)
	return result.Err
}

func GetAllUploads(limit, page int, where string, args []interface{}) *resp.Response {
	as := &resp.Response{}
	// 先获取总条数
	err := DB.GetOneIn("select count(id) from audio_upload "+where, args...).Scan(&as.Count)
	if err != nil {
		as.Code = 1
		as.Msg = err.Error()
		golog.Error(err)
		return as
	}
	page, start, limit := xmux.GetLimit(as.Count, page, limit)
	as.Page = page
	args = append(args, start, limit)

	// where += " order by create_time desc limit ?,?"
	videos := make([]*Upload, 0)
	where += " order by id desc limit ?,?"
	result := DB.SelectIn(&videos, `select *  from audio_upload `+where, args...)
	if result.Err != nil {
		as.Code = 1
		as.Msg = result.Err.Error()
		golog.Error(result.Err)
		return as
	}

	as.Data = videos
	return as

}

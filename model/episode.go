package model

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/hyahm/golog"
)

type Episode struct {
	ID            int64  `json:"id"`
	VideoId       int64  `json:"video_id"`       // 总集的id
	UpdateTime    int64  `json:"update_time"`    // 更新时间
	CreateTime    int64  `json:"create_time"`    // 添加时间
	Num           int    `json:"num"`            // 集数
	Program       string `json:"program"`        // 综艺节目专用第几期
	Name          string `json:"name"`           // 集数的名字
	PlayUrl       string `json:"play_url"`       // 播放地址
	DownloadUrl   string `json:"download_url"`   // 下载地址
	ThumbLongview string `json:"thumb_longview"` // 大长预览图
	Thumbnail     string `json:"thumbnail"`      // 缩略图
	ThumbVer      string `json:"thumb_ver"`      //  纵向缩略图
	ThumbHor      string `json:"thumb_hor"`      // 横向缩略图
	Duration      int    `json:"duration"`       // 时长
	ThumbSeries   []int  `json:"thumb_series"`   // 缩略图索引值
	Webp_count    int    `json:"webp_count"`     // 动态图个数
	Webp          string `json:"webp"`           // 动态图
	Preview       string `json:"preview"`        // 预览试看地址
	Status        int    `json:"status"`         // 脚本状态
	Message       string `json:"message"`        // 信息
}

func GetEpisodeByVideoIdNumProgram(video_id int64, num int, program string, overwrite bool) (*Episode, error) {
	// 通过VideoId， Num， Program 来确定唯一的 episode
	e := &Episode{}
	err := DB.GetOne("select id from episode where video_id=? and num=? and program=?", video_id, num, program).Scan(&e.ID)

	if err == sql.ErrNoRows {
		result := DB.Insert("insert into episode(video_id, num, program, create_time) values(?,?,?,?)",
			video_id, num, program, time.Now().Unix())
		if result.Err != nil {
			return nil, result.Err
		}
		e.ID = result.LastInsertId
		return e, nil
	}
	if err != nil {
		return nil, err

	}
	if !overwrite {
		return nil, errors.New("存在视频")
	}
	return e, nil
}

func (e *Episode) Update() error {
	thumb_series, err := json.Marshal(e.ThumbSeries)
	if err != nil {
		golog.Error(err)
	}
	result := DB.Update(`update episode set update_time=?, name=?,
	play_url=?,download_url=?,thumb_longview=?,thumbnail=?,thumb_ver=?,
	thumb_hor=?,duration=?,thumb_series=?,webp_count=?,
	webp=?,preview=? where id=?`, e.UpdateTime, e.Name, e.PlayUrl,
		e.DownloadUrl, e.ThumbLongview, e.Thumbnail, e.ThumbVer,
		e.ThumbHor, e.Duration, thumb_series,
		e.Webp_count, e.Webp, e.Preview, e.ID)
	return result.Err
}

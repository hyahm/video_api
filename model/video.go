package model

import (
	"api/resp"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

//  10: 等待资源  5: 处理失败   1: 处理中   2: 处理成功
// 1: 审核通过  4: 审核失败   3: 需要审核 ， 6 等待旋转, 7: 停止处理
type Video struct {
	ID             int64   `json:"id" db:"id,default"`
	Identifier     string  `json:"identifier" db:"identifier,default"`            // 唯一标识
	Title          string  `json:"title"  db:"title,default"`                     // 电视或电影的标题
	Filename       string  `json:"filename"  db:"filename,default"`               // 文件名
	Name           string  `json:"name"  db:"name,default"`                       // 电视或电影的标题
	Actor          string  `json:"actor"  db:"actor,default"`                     // 演员
	Uploader       string  `json:"uploader"  db:"uploader,default"`               // 第三方上传的用户，
	CategoryId     int64   `json:"category_id"  db:"category_id,default"`         // 大分类名
	Comefrom       int     `json:"comefrom"  db:"comefrom,default"`               // 分类来源
	SubcategoryIds []int64 `json:"subcategory_ids"  db:"subcategory_ids,default"` // 二级分类名, 入库是个json
	UID            int64   `json:"uid"  db:"uid,default"`                         // 用户id
	RuleId         int64   `json:"rule_id"  db:"rule_id,default"`                 // 使用的水印规则
	CreateTime     int64   `json:"create_time"  db:"create_time,default"`
	UpdateTime     int64   `json:"update_time"  db:"update_time,default"`
	OverWrite      bool    `json:"overwrite"  db:"overwrite,default"`
	Pool           bool    `json:"pool"  db:"pool,default"`
	Shelves        bool    `json:"shelves"  db:"shelves,default,force"`
	IsUpload       bool    `json:"isupload"  db:"isupload,default"`
	PostId         int64   `json:"post_id"  db:"post_id,default"`
	UploadUID      int64   `json:"upload_id"  db:"upload_id,default"`
	IsSpider       bool    `json:"isspider"  db:"isspider,default"`
	Status         int     `json:"status"  db:"status,default"`
	Msg            string  `json:"msg"  db:"msg,default"`
	OwnerID        int64   `json:"owner_id"  db:"owner_id,default"`
	CutTimes       int     `json:"cut_times"  db:"cut_times,default,force"`
	ResourceID     int64   `json:"resource_id"  db:"resource_id,default"`
	Size           int64   `json:"size"  db:"size,default"`
	ProjectId      int64   `json:"project_id"  db:"project_id,default"`
	Coin           int     `json:"coin"  db:"coin,default"`
}

var ErrorNotRule = errors.New("rule not found")

func (video *Video) UpdateVideoStatus() (int64, error) {
	video.UpdateTime = time.Now().Unix()
	result := DB.UpdateInterface(video, `update video set $set where id=?`, video.ID)
	if video.Status == 2 {
		DB.Update("update video set cut_times=cut_times+1 where id=?", video.ID)
	}
	return result.RowsAffected, result.Err
}

func GetUploadSuccessCount(uids []int64, start int64) (int, error) {
	var count int
	err := DB.GetOneIn("select count(id) from video where uid in (?) and isupload=true and create_time between ? and ?", uids, start, start+86400).Scan(&count)

	return count, err
}

func GetFtpSuccessCount(uids []int64, start int64) (int, error) {
	var count int
	err := DB.GetOneIn("select count(id) from video where uid in (?) and isupload=false and status=2 and create_time between ? and ?", uids, start, start+86400).Scan(&count)

	return count, err
}

func GetFtpFailedCount(uids []int64, start int64) (int, error) {
	var count int
	err := DB.GetOneIn("select count(id) from video where uid in (?) and isupload=false and status<>2 and create_time between ? and ?", uids, start, start+86400).Scan(&count)

	return count, err
}

// 判断是否存在记录
func ExsitsIdentifier(identifier string) (bool, error) {
	var id int64
	err := DB.GetOne("select id from video where identifier=?", identifier).Scan(&id)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// 判断是否存在记录
func ExsitVideo(username, rulename, identifier string) (*Video, error) {

	video := &Video{
		Identifier: identifier,
	}
	// 先获取uid，
	var err error
	video.UID, err = GetUserIdByUsername(username)
	if err != nil {
		golog.Error(err)
		return nil, err
	}
	video.RuleId, err = GetRuleIdByUidAndRuleName(video.UID, rulename)
	if err != nil && err != sql.ErrNoRows {
		golog.Error(err)
		return nil, err
	}
	err = video.GetVideoIdAndPostId()
	if err != nil {
		golog.Error(err)
		return nil, err
	}
	return video, nil
}

func (video *Video) ExsitVideo() error {
	// videoLocker.Lock()
	// defer videoLocker.Unlock()
	err := DB.GetOne("select id from video where identifier=? and uid=? and rule_id=?", video.Identifier,
		video.UID, video.RuleId).Scan(&video.ID)
	if err == sql.ErrNoRows {
		return nil
	}

	return err
}

func (video *Video) GetVideoById(id interface{}) error {
	// 通过uid, rid, identifier 获取 id,post_id
	result := DB.Select(&video, "select * from video where id=? ", id)
	return result.Err
}

func (video *Video) DeleteVideoById(id, postid int64) error {
	// 通过uid, rid, identifier 获取 id,post_id
	result := DB.Delete("delete from video where id=? and pid=?", id, postid)
	return result.Err
}

// 通过identifer  uid, ruleid  获取video_id 和 post_id
func (video *Video) GetVideoIdAndPostId() error {
	// 通过uid, rid, identifier 获取 id,post_id
	err := DB.GetOne("select id, post_id from video where identifier=? and uid=? and rule_id=?",
		video.Identifier, video.UID, video.RuleId).Scan(&video.ID, &video.PostId)
	if err == sql.ErrNoRows {
		return nil
	}
	return err
}

// 通过identifer  uid, ruleid  获取 post_id
func (video *Video) GetPostId() error {
	// 通过uid, rid, identifier 获取 id,post_id
	return DB.GetOne("select post_id from video where id=?", video.ID).Scan(&video.PostId)
}

// 通过username, rulename, identifier 获取video id， 如果不存在就创建video， 返回 Video指针
func GetIDByIdentifierUserRule(username, rulename, identifier string) (*Video, error) {
	video := &Video{}
	var err error
	// 用户都没找到的话， 那么直接报错
	video.UID, err = GetUserIdByUsername(username)
	if err != nil {
		golog.Error(err)
		return nil, err
	}
	// 根据用户uid和规则获取ruleid, 没找到就是0, rulename 为空规则的id就是0
	if strings.Trim(rulename, " ") != "" {
		video.RuleId, err = GetRuleIdByUidAndRuleName(video.UID, rulename)
		golog.Error(err)
		if err != nil && err != sql.ErrNoRows {
			return nil, err
		}
	}
	// 找分类id

	// 通过uid, rid, identifier 获取 videoid
	err = DB.GetOne("select id from video where identifier=? and uid=? and rule_id=?", identifier, video.UID, video.RuleId).Scan(&video.ID)
	if err != nil {
		if err == sql.ErrNoRows {
			// 如果没找到videoid， 那么创建一个
			result := DB.Insert("insert into video(identifier, uid, rule_id, create_time, subcategory_ids, actors, description) values(?,?,?,?, '[]', '[]', '')", identifier, video.UID, video.RuleId, time.Now().Unix())
			if result.Err != nil {
				golog.Error(result.Err)
				return nil, result.Err
			}
			video.ID = result.LastInsertId
			return video, nil
		}
		golog.Error(err)
		return nil, err
	}
	return video, nil
}

func (video *Video) UpdateByUid() error {
	video.UpdateTime = time.Now().Unix()
	result := DB.UpdateInterface(video, `update video set $set where id=? and uid=?`, video.ID, video.UID)
	golog.Info(result.Sql)
	return result.Err
}

func (video *Video) Update() error {
	// 更新 video 表和 postparams 表
	// video 表除了唯一标识的东西， 其他的都需要修改

	// 获取分类id， 获取子分类id

	// subcate, err := json.Marshal(video.SubcategoryIds)
	// if err != nil {
	// 	golog.Error(err)
	// }

	video.UpdateTime = time.Now().Unix()
	result := DB.UpdateInterface(video, `update video set $set where id=?`, video.ID)
	return result.Err
}

func (video *Video) UpdateStatus() error {
	// 更新 video 表和 postparams 表
	// video 表除了唯一标识的东西， 其他的都需要修改

	// 获取分类id， 获取子分类id

	// subcate, err := json.Marshal(video.SubcategoryIds)
	// if err != nil {
	// 	golog.Error(err)
	// }
	video.UpdateTime = time.Now().Unix()
	result := DB.Update(`update video set status=?, update_time=? where id=?`,
		video.Status, video.UpdateTime, video.ID)
	return result.Err
}

// 新增
func (video *Video) Insert() error {
	// 更新 video 表和 postparams 表
	// video 表除了唯一标识的东西， 其他的都需要修改
	video.CreateTime = time.Now().Unix()
	result := DB.InsertInterfaceWithID(video, `insert into video($key) values($value)`)
	video.ID = result.LastInsertId
	return result.Err
}

func (video *Video) InsertStatus() error {
	// 更新 video 表和 postparams 表
	// video 表除了唯一标识的东西， 其他的都需要修改
	video.CreateTime = time.Now().Unix()
	result := DB.InsertInterfaceWithoutID(video, "insert into video($key) values($value)")
	return result.Err
}

// 新增
// func (video *Video) Insert() error {
// 	// 更新 video 表和 postparams 表
// 	// video 表除了唯一标识的东西， 其他的都需要修改

// 	// subcate, err := json.Marshal(video.Subcate)
// 	// if err != nil {
// 	// 	golog.Error(err)

// 	// }
// 	ids, err := DB.InsertInterfaceWithID(video, `insert into video($key) values($value)`)
// 	video.ID = ids[0]
// 	return err
// }

type SimpleInfo struct {
	ID    int64  `json:"id"`
	Cover string `json:"cover"`
	Title string `json:"title"`
	Count int    `json:"count"`
}

// 通过分类获取分页的数据
func GetSimpleByEnglishStartEnd(english string, start, end int) ([]*SimpleInfo, error) {
	sis := make([]*SimpleInfo, 0)

	rows, err := DB.GetRows(`select id, title, count, cover 
	from video where category_id=(select id from category where english=?) 
	order by update_time desc limit ?,?`, english, start, end)
	if err != nil {
		golog.Error(err)
		return sis, err
	}
	defer rows.Close()
	for rows.Next() {
		si := &SimpleInfo{}
		err = rows.Scan(&si.ID, &si.Title, &si.Count, &si.Cover)
		if err != nil {
			golog.Error(err)
			continue
		}
		sis = append(sis, si)
	}
	return sis, nil
}

func GetCountByVideoCategory(english string) (int, error) {
	var count int
	err := DB.GetOne(`select count(id) from video where category_id=(select id from category where english=?)`, english).Scan(&count)
	return count, err
}

type Title struct {
	Cat      string `json:"cat"`
	Title    string `json:"title"`
	Subcat   string `json:"subcat"`
	Actor    string `json:"actor"`
	Uploader string `json:"uploader"`
}

// type ResponseVideo struct {
// 	ID         int64      `json:"id"`
// 	Identifier string     `json:"identifier"`
// 	Filename   string     `json:"filename"`
// 	Name       string     `json:"name"`
// 	Rule       string     `json:"rule"`
// 	OverWrite  bool       `json:"overwrite"`
// 	Video      *Title     `json:"video"`
// 	Comefrom   int        `json:"comefrom"`
// 	Postparam  *Postparam `json:"postparam,omitempty"`
// 	CreateTime int64      `json:"create_time"`
// 	UpdateTime int64      `json:"update_time"`
// 	Msg        string     `json:"msg"`
// 	Status     int        `json:"status"`
// 	Pool       bool       `json:"pool"`
// 	Uid        int64      `json:"uid"`
// }

func DeleteVideo(uid int64, id interface{}) error {
	var postId int64
	var err error
	if uid == goconfig.ReadInt64("server.adminId", 1) {
		err = DB.GetOne("select post_id from video where id=? ", id).Scan(&postId)
	} else {
		err = DB.GetOne("select post_id from video where id=? and status not in (1,2) and uid=?", id, uid).Scan(&postId)
	}

	if err != nil {
		golog.Error(err)
		return err
	}
	// 删除 postpram, 忽略删除错误
	postparam := Postparam{ID: postId}
	postparam.Delete()
	// 然后删除 video
	DB.Delete("delete from video where id=?", id)
	return nil
}

// 分页
func GetVideoList(limit, page int, where string, order string, args []interface{}) *resp.Response {
	// return:  audios, page, count, error
	// 获取用户的视频列表
	// where 条件

	as := &resp.Response{}
	// 先获取总条数
	err := DB.GetOneIn("select count(id) from video "+where, args...).Scan(&as.Count)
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
	videos := make([]*Video, 0)
	where += " order by " + order + " desc limit ?,?"
	result := DB.SelectIn(&videos, `select * from video `+where, args...)
	golog.Info(result.Sql)
	if result.Err != nil {
		as.Code = 1
		as.Msg = result.Err.Error()
		golog.Error(result.Err)
		return as
	}

	as.Data = videos
	return as
}

type Statistics struct {
	Uid   int64 `json:"uid"`
	Count int   `json:"count"`
}

func GetDashBoard(uid, start int64) ([]Statistics, error) {
	stats := make([]Statistics, 0)
	m := make(map[int64]int)
	if uid == goconfig.ReadInt64("server.adminId", 1) {
		rows, err := DB.GetRows("select uid, count(uid) from video where status=2 and update_time between ? and ? group by uid",
			start, start+24*60*60,
		)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var id int64
			var count int
			err = rows.Scan(&id, &count)
			if err != nil {
				continue
			}
			if count == 0 {
				// 0的不统计
				continue
			}
			m[id] = count
		}
	} else {
		var id int64
		var count int
		err := DB.GetOne("select uid, count(uid) from video where uid=? and status=2 and update_time between ? and ? group by uid",
			uid, start, start+24*60*60,
		).Scan(&id, &count)
		if err != nil {
			return nil, err
		}
		m[id] = count
	}
	// select uid, count(uid) from video
	// where uid in (71,72) and status=2 and update_time between 1627401600 and 1627488000 group by uid \G;
	//
	// 先判断是不是管理员
	// videoCount := make(map[string]int)
	for k, v := range m {
		stats = append(stats, Statistics{Uid: k, Count: v})
	}
	return stats, nil
}

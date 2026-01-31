package model

import (
	"api/resp"
	"database/sql"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

type Image struct {
	ID         int64  `json:"id" db:"id,default"`
	Identifier string `json:"identifier" db:"identifier"`    // 唯一标识
	Title      string `json:"title"  db:"title"`             // 电视或电影的标题
	Filename   string `json:"filename"  db:"filename"`       // 文件名
	Name       string `json:"name"  db:"name"`               // 电视或电影的标题
	Actor      string `json:"actor"  db:"actor"`             // 演员
	Uploader   string `json:"uploader"  db:"uploader"`       // 第三方上传的用户，
	CategoryId int64  `json:"category_id"  db:"category_id"` // 大分类名
	// Comefrom       int           `json:"comefrom"  db:"comefrom"`               // 分类来源
	SubcategoryIds []int64       `json:"subcategory_ids"  db:"subcategory_ids"` // 二级分类名, 入库是个json
	UID            int64         `json:"uid"  db:"uid"`                         // 用户id
	RuleId         int64         `json:"rule_id"  db:"rule_id"`                 // 使用的水印规则
	CreateTime     int64         `json:"create_time"  db:"create_time"`
	UpdateTime     int64         `json:"update_time"  db:"update_time"`
	OverWrite      bool          `json:"overwrite"  db:"overwrite"`
	URL            string        `json:"url" db:"url"` // 域名前缀， 根 thumb_series 拼接成完整图片地址
	ThumbSeries    []interface{} `json:"thumb_series"  db:"thumb_series"`
	UploadUID      int64         `json:"upload_id"  db:"upload_id"`
	Status         int           `json:"status"  db:"status"`
	CutTimes       int           `json:"-"  db:"cut_times"`
	Msg            string        `json:"msg"  db:"msg"`
}

func (image *Image) GetImageById(id interface{}) error {
	result := DB.Select(&image, "select * from image where id=?", id)
	return result.Err
}

func DeleteImage(uid int64, id interface{}) error {
	var ID int64
	var err error
	if uid == goconfig.ReadInt64("server.adminId", 1) {
		err = DB.GetOne("select id from image where id=? ", id).Scan(&ID)
	} else {
		err = DB.GetOne("select id from image where id=? and status not in (1,2) and uid=?", id, uid).Scan(&ID)
	}
	if err != nil {
		golog.Error(err)
		return err
	}
	// 然后删除 video
	DB.Delete("delete from image where id=?", id)
	return nil
}

func ExsitImage(username, rulename, identifier string) (*Image, error) {
	image := &Image{
		Identifier: identifier,
	}
	// 先获取uid，
	var err error
	image.UID, err = GetUserIdByUsername(username)
	if err != nil {
		golog.Error(err)
		return nil, err
	}
	image.RuleId, err = GetRuleIdByUidAndRuleName(image.UID, rulename)
	if err != nil && err != sql.ErrNoRows {
		golog.Error(err)
		return nil, err
	}
	err = image.Exist()
	if err != nil {
		golog.Error(err)
		return nil, err
	}
	return image, nil
}

func (image *Image) Exist() error {
	err := DB.GetOne("select id from image where identifier=? and uid=? and rule_id=? ", image.Identifier, image.UID, image.RuleId).Scan(&image.ID)
	if err != nil && err == sql.ErrNoRows {
		return nil
	}
	return err
}

func (image *Image) Insert() error {
	result := DB.InsertInterfaceWithID(image, "insert into image($key) values($value)")
	if result.Err != nil {
		return result.Err
	}
	image.ID = result.LastInsertId
	return nil
}

func (image *Image) Update() error {
	result := DB.UpdateInterface(image, "update image set $set where id=? ", image.ID)
	return result.Err
}

// 分页
func GetImageList(limit, page int, where string, args []interface{}) *resp.Response {
	// return:  audios, page, count, error
	// 获取用户的视频列表
	// where 条件

	as := &resp.Response{}
	var err error
	// 先获取总条数
	err = DB.GetOneIn("select count(id) from image "+where, args...).Scan(&as.Count)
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
	images := make([]*Image, 0)
	where += " order by id desc limit ?,?"
	result := DB.SelectIn(&images, `select * from image `+where, args...)
	if result.Err != nil {
		as.Code = 1
		as.Msg = err.Error()
		golog.Error(err)
		return as
	}

	as.Data = images
	return as
}

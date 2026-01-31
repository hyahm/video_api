package handle

import (
	"strings"
)

type Search struct {
	Title      string `json:"Title"`
	Uploader   int64  `json:"uploader"`
	Identifier string `json:"identifier"`
	Status     int64  `json:"status"`
	Limit      int    `json:"limit"`
	Message    string `json:"message"`
	Page       int    `json:"page"`
	Typ        int    `json:"typ"`
	OrderBy    string `json:"order_by"`
	Shelves    bool   `json:"shelves"`

	condition string
	args      interface{}
}

func (s *Search) MakeSpiderVideoWhere(projectUsers []int64) (string, []interface{}) {
	return s.makeSpriderWhere(projectUsers, "where isspider=true  ")
}

func (s *Search) MakeUploadVideoWhere(uids []int64) (string, []interface{}) {
	return s.makeuploadWhere(uids, "where status=3  ")
}

func (s *Search) MakeVideoWhere(uids []int64) (string, []interface{}) {
	return s.makeWhere("where status in (10,5,1,2) and pool=false ", uids)
}

func (s *Search) MakeImageWhere(uids []int64) (string, []interface{}) {
	return s.makeWhere(" where 1=1 ", uids)
}

func (s *Search) makeSpriderWhere(uids []int64, where string) (string, []interface{}) {
	// 属于哪个项目， 能审核项目的用户
	aw := make(map[string]interface{})
	if s.condition != "" {
		aw[s.condition] = s.args
	}
	if s.Title != "" {
		aw["title like ?"] = "%" + s.Title + "%"
	}
	// aw[" shelves=?"] = s.Shelves
	if len(uids) > 0 {
		aw["user_id in (?)"] = uids
	}

	if s.Identifier != "" {
		aw["identifier like ?"] = "%" + s.Identifier + "%"
	}
	if s.Status > 0 {
		aw["shelves=?"] = s.Status == 3
	}
	// if uid != goconfig.ReadInt64("server.adminId", 1) && uid > 0 {
	// 	aw["user_id=?"] = uid
	// }
	args := make([]interface{}, 0, len(aw))
	if len(aw) > 0 {
		where += " and "
	}
	temp := make([]string, 0, len(aw))
	for k, v := range aw {
		temp = append(temp, k)
		args = append(args, v)
	}
	where += strings.Join(temp, " and ")
	return where, args
}

func (s *Search) makeuploadWhere(uids []int64, where string) (string, []interface{}) {
	// 属于哪个项目， 能审核项目的用户
	aw := make(map[string]interface{})
	if s.condition != "" {
		aw[s.condition] = s.args
	}
	if s.Title != "" {
		aw["title like ?"] = "%" + s.Title + "%"
	}
	if len(uids) > 0 {
		aw[" uid in (?) "] = uids
	}
	// if uid == goconfig.ReadInt64("server.adminId", 1) && s.Uploader > 0 {
	// 	aw["user_id=?"] = s.Uploader
	// }
	if s.Uploader > 0 {
		aw["uid=?"] = s.Uploader
	}
	if s.Identifier != "" {
		aw["identifier like ?"] = "%" + s.Identifier + "%"
	}
	if s.Status > 0 {
		aw["status=?"] = s.Status
	}
	aw["typ=?"] = s.Typ
	// if uid != goconfig.ReadInt64("server.adminId", 1) && uid > 0 {
	// 	aw["user_id=?"] = uid
	// }
	args := make([]interface{}, 0, len(aw))
	if len(aw) > 0 {
		where += " and "
	}
	temp := make([]string, 0, len(aw))
	for k, v := range aw {
		temp = append(temp, k)
		args = append(args, v)
	}
	where += strings.Join(temp, " and ")
	return where, args
}

func (s *Search) MakePoolWhere() (string, []interface{}) {
	where := "where status=2 and shelves=true and isspider=1 "
	// where := "where shelves=true "
	aw := make(map[string]interface{})
	if s.condition != "" {
		aw[s.condition] = s.args
	}
	if s.Title != "" {
		aw["title like ?"] = "%" + s.Title + "%"
	}
	if s.Identifier != "" {
		aw["identifier like ?"] = "%" + s.Identifier + "%"
	}
	args := make([]interface{}, 0, len(aw))
	if len(aw) > 0 {
		where += " and "
	}
	temp := make([]string, 0, len(aw))
	for k, v := range aw {
		temp = append(temp, k)
		args = append(args, v)
	}
	where += strings.Join(temp, " and ")
	return where, args
}

func (s *Search) makeWhere(where string, uids []int64) (string, []interface{}) {
	// 爬虫审核， 判断是超级管理员，管理员还是普通用户
	aw := make(map[string]interface{})
	if s.condition != "" {
		aw[s.condition] = s.args
	}
	if s.Message != "" {
		aw["msg like ?"] = "%" + s.Message + "%"
	}
	if s.Uploader > 0 {
		aw[" uid=? "] = s.Uploader
	} else if len(uids) > 0 {
		aw[" uid in (?) "] = uids
	}
	if s.Title != "" {
		aw["title like ?"] = "%" + s.Title + "%"
	}
	if s.Identifier != "" {

		aw["identifier like ?"] = "%" + s.Identifier + "%"
	}
	if s.Status > 0 {
		aw["status=?"] = s.Status
	}
	args := make([]interface{}, 0, len(aw)+2)
	if len(aw) > 0 {
		where += " and "
	}
	temp := make([]string, 0, len(aw))
	for k, v := range aw {
		temp = append(temp, k)
		args = append(args, v)
	}
	where += strings.Join(temp, " and ")
	return where, args
}

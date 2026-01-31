package model

import (
	"encoding/json"
	"errors"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
)

// 规则表
type Rule struct {
	ID             int64  `json:"id"`
	UID            int64  `json:"admin_user_id"`
	Name           string `json:"title"` // 必须英文字母下划线
	Value          []byte `json:"rule"`  // 保存的json
	Disable        bool   `json:"disable"`
	CreateTime     int64  `json:"add_time"`
	UpdateTime     int64  `json:"update_time"`
	RuleType       int64  `json:"rule_type"`
	ResolvingPower int    `json:"resolving_power"`
	Status         bool   `json:"status"`
	ApiPath        string `json:"api_path"`
}

type NewRule struct {
	ID      int64       `json:"id" db:"id,default"`
	UID     int64       `json:"uid" db:"uid"`
	Name    string      `json:"name" db:"name"`                   // 必须英文字母下划线
	Value   NewRuleData `json:"value,omitempty" db:"value,force"` // 保存的json
	Disable bool        `json:"disable" db:"disable"`
	// 0 视频   1  图片
	RuleType int `json:"rule_type" db:"rule_type"`
}

func GetRuleById(id interface{}) (*NewRule, error) {
	nr := &NewRule{}
	result := DB.Select(&nr, "select * from rule where id=?", id)
	return nr, result.Err
}

func (nr *NewRule) Delete() (int64, error) {
	result := DB.Delete("delete from rule where id=?", nr.ID)
	return result.RowsAffected, result.Err
}

func GetRuleByRuleName(rule string, uid int64) (int64, int, error) {
	var ruleId int64
	var typ int
	err := DB.GetOne("select id,rule_type from rule where name=? and uid=?", rule, uid).Scan(&ruleId, &typ)
	return ruleId, typ, err
}

// 通过规则名用户名和类型获取规则
func GetRuleByUserAndName(user, rulename, ruleType interface{}) (*NewRule, error) {
	nr := &NewRule{}
	result := DB.Select(&nr, `select * from 
		rule where uid=(select id from users where username=?) and rule_type=? and name=?`, user, ruleType, rulename)
	return nr, result.Err
}

func GetAllRule() ([]NewRule, error) {
	rs := make([]NewRule, 0)
	err := DB.Select(&rs, "select id, uid, name, disable, rule_type from rule where disable=0").Err
	return rs, err
}

func GetMyRules(uid int64) ([]NewRule, error) {
	rs := make([]NewRule, 0)
	// 管理用户
	result := DB.Select(&rs, "select * from rule where uid = ? or uid in (select id from users where create_id=?) ", uid, uid)
	return rs, result.Err
}

func (nr *NewRule) Insert() error {
	result := DB.InsertInterfaceWithoutID(nr, "insert into rule($key) values($value)")
	return result.Err
}

func (nr *NewRule) Copy(uid int64) error {
	// 获取用户信息
	rule, err := GetRuleById(nr.ID)
	if err != nil {
		golog.Error(err)
		return err
	}
	rule.ID = 0
	rule.Name = nr.Name
	havePerm := false
	// 如果是管理员用户, 可以复制所有
	if uid == goconfig.ReadInt64("server.adminId", 1) {
		havePerm = true
	} else {
		uids, err := GetUserByMridAndManagerUid(uid)
		if err != nil {
			golog.Error(err)
			return err
		}
		for _, v := range uids {
			if v == rule.UID {
				havePerm = true
				break
			}
		}
	}
	// 如果是false， 查看是不是自己的
	if !havePerm {
		havePerm = rule.UID == uid
	}
	if !havePerm {
		return errors.New("no permission")
	}
	// 如果是普通管理员用户，只能复制自己管理的
	// 普通用户只能复制自己的
	result := DB.InsertInterfaceWithID(rule, "insert into rule($key) values($value)")
	if result.Err != nil {
		golog.Error(result.Err)
		return result.Err
	}
	nr.ID = result.LastInsertId
	return nil
}
func (nr *NewRule) Update() error {
	result := DB.UpdateInterface(nr, "update rule set $set where id=?", nr.ID)
	return result.Err
}

type URule struct {
	AudioUrl       string `json:"audio_url"`
	AudioImage     string `json:"audio_image"`
	ImageUrl       string `json:"image_url"`
	Position       string `json:"position"` // 类型错误
	Conent         string `json:"conent"`
	ConentColor    string `json:"conent_color"`
	FontSize       string `json:"font_size"`       // 类型错误
	ContentPostion string `json:"content_postion"` // 类型错误
	ScrollTime     string `json:"scroll_time"`     // 类型错误
	ScrollTime_two string `json:"scroll_time_two"` // 类型错误
	Border         int    `json:"border"`
	Shadow         string `json:"shadow"`
	Spacing        int    `json:"spacing"`
	BeforeTime     string `json:"before_time"`
	AfterTime      string `json:"after_time"`
	On             string `json:"on"`
	Encrypt        string `json:"encrypt"`
	Time           string `json:"time"`
	LetTitle       string `json:"let_title"`
	Margin         string `json:"margin"`
	Bitrate        int    `json:"bitrate"`
	VideoRatio     string `json:"video_ratio"`
	Fps            int    `json:"fps"`
	Padding        string `json:"padding"`
	WebpStart      string `json:"webp_start"`
	WebpInterval   string `json:"webp_interval"`
	WebpCount      string `json:"webp_count"`
}

// json 字段的值
type RuleData struct {
	ID       int64  `json:"id,omitempty"`
	UID      int64  `json:"uid,omitempty"`
	Title    string `json:"title,omitempty"`
	Enable   bool   `json:"enable,omitempty"`    // 片头水印广告
	RuleType int    `json:"rule_type,omitempty"` // 片头水印广告
	Font     Font   `json:"font"`
	Webp     Webp   `json:"webp"`
	Logo     Logo   `json:"logo"`
	M3u8     M3u8   `json:"m3u8"`
	Head     Head   `json:"head"`
	Ad       Ad     `json:"ad"`
	Before   int    `json:"before"`
	After    int    `json:"after"`
	ApiPath  string `json:"api_path"`
	Resolve  int    `json:"resolve"`
}

// json 字段的值
type NewRuleData struct {
	RuleType    int    `json:"rule_type,omitempty"` // 片头水印广告
	Font        Font   `json:"font"`
	Webp        Webp   `json:"webp"`
	Logo        Logo   `json:"logo"`
	M3u8        M3u8   `json:"m3u8"`
	Head        Head   `json:"head"`
	Ad          Ad     `json:"ad"`
	Before      int    `json:"before"`
	After       int    `json:"after"`
	ApiPath     string `json:"api_path"`
	Resolve     int    `json:"resolve"`
	ImageFormat int    `json:"image_format"`
}

func (rd *RuleData) SetDefault() {
	// 设置默认值
}

type Ad struct {
	Enable bool   `json:"enable"`
	Url    string `json:"url"`
	Start  int    `json:"start"`
	Stay   int    `json:"stay"`
}

type Logo struct {
	Enable   bool   `json:"enable"`
	ImageUrl string `json:"image_url"` // 视频logo
	Position int    `json:"position"`  // 位置 0,1,2,3  左上  右上   左下  右下
	Padding  int    `json:"padding"`   // 距离的边距
	Scale    int    `json:"scale"`     // 缩小比例
}

func (logo *Logo) SetDefault() {
	// 设置默认值
}

type M3u8 struct {
	Encrypt  bool `json:"encrypt"`  // 片头时间多少秒开始
	Enable   bool `json:"enable"`   // 片头时间多少秒开始
	Interval int  `json:"interval"` // 片头时间多少秒开始
	Bitrate  int  `json:"bitrate"`  // 比特率
	Fps      int  `json:"fps"`      // 帧数
}

func (m3u8 *M3u8) SetDefault() {
	// 设置默认值
	if m3u8.Interval == 0 {
		m3u8.Interval = 1
	}
}

type Webp struct {
	Enable   bool `json:"enable"`   // webp 的起点时间
	Start    int  `json:"start"`    // webp 的起点时间
	Interval int  `json:"interval"` // webp 的间隔时间
	Count    int  `json:"count"`    // 一共截取多少次
	Length   int  `json:"length"`   // 截取一次多长时间
}

func (webp *Webp) SetDefault() {
	// 设置默认值
	if webp.Interval == 0 {
		webp.Interval = 1
	}
	if webp.Count == 0 {
		webp.Count = 10
	}
}

type Head struct {
	Enable   bool   `json:"enable"`
	VideoUrl string `json:"video_url"`
}

type Font struct {
	Enable   bool   `json:"enable"`
	Text     string `json:"text"`     // 文字内容
	Color    string `json:"color"`    // 文字颜色  16进制
	Size     int    `json:"size"`     // 文字大小
	Position int    `json:"position"` // 0,1,2  上中下
	Interval int    `json:"interval"` // 滚动间隔
	Scroll   int    `json:"scroll"`   // 文字滚动时间
	Border   int    `json:"border"`   // 文字边框
	Shadow   bool   `json:"shadow"`   // 文字阴影
	Space    int    `json:"space"`    // 文字间间隔
}

func (font *Font) SetDefault() {
	// 设置默认值
	if font.Interval == 0 {
		font.Interval = 60
	}
	if font.Scroll == 0 {
		font.Scroll = len(font.Text) / 2
	}
}

func GetRuleIdByUidAndRuleName(uid int64, rulename string) (int64, error) {
	var rid int64
	err := DB.GetOne("select id from rule where uid=? and name=? and disable=false", uid, rulename).
		Scan(&rid)
	if err != nil {
		return 0, err
	}
	return rid, nil
}

func GetRuleNameByID(id int64) (string, error) {
	var rulename string
	err := DB.GetOne("select name from rule where id=? and disable=false", id).Scan(&rulename)
	if err != nil {
		return "", err
	}
	return rulename, nil
}

func GetRuleApiByID(id int64) (string, error) {
	var rule []byte
	err := DB.GetOne("select value from rule where id=? and disable=false", id).Scan(&rule)
	if err != nil {
		golog.Error(err)
		return "", err
	}
	value := RuleData{}
	err = json.Unmarshal(rule, &value)
	if err != nil {
		golog.Error(err)
		return "", err
	}
	return value.ApiPath, nil
}

func UpdateRuleCreateId(id, owner, uid interface{}) error {
	if uid == goconfig.ReadInt64("server.adminId", 1) {
		result := DB.Update("update rule set uid=? where id=?", owner, id)
		return result.Err
	} else {
		// 获取所属用户
		golog.Info(uid)
		uids, err := GetUserByMridAndManagerUid(uid)
		if err != nil {
			golog.Error(err)
			return err
		}
		golog.Info(uids)
		if len(uids) == 0 {
			return errors.New("no permission")
		}
		result := DB.UpdateIn("update rule set uid=? where id=? and uid in (?)", owner, id, uids)
		if err != nil {
			golog.Error(err)
			return err
		}
		return result.Err
	}
}

func GetRuleByUidAndTitle(uid int64, title string) (*Rule, error) {
	var value string
	rule := &Rule{}
	err := DB.GetOne("select id,title,admin_user_id,value,status,api_path,resolving_power,rule_type from admin_user_rule where admin_user_id=? and title=?",
		uid, title).Scan(&rule.ID, &rule.Name, &rule.UID, &value, &rule.Status, &rule.ApiPath, &rule.ResolvingPower, &rule.RuleType)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal([]byte(value), &rule.Value)
	return rule, err
}

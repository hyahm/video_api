package model

type RuleType struct {
	ID  int64 `json:"id"`
	Typ int   `json:"typ"` // 类型  视频还是图片
}

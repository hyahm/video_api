package cache

var (
	ManagerPermId int64
	UploadPermId  int64
	PoolPermId    int64
	SpiderPermId  int64
	VideoPermId   int64
)

type Page int

const (
	POOL   Page = 1
	SPIDER      = iota
	UPLOAD
	CATEGORY
	SERVER
	USER
	FTP
	VIDEO
	MANAGER
)

func (p Page) ToInt64() int64 {
	return int64(p)
}

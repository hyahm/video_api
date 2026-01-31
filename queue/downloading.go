package queue

const downloading = "u5_downloading"

// type Downloading struct {
// 	Filename string `json:"filename"`
// }

func AddDownloading(filename string) {
	dd := rconn.NewSet()
	dd.SAdd(downloading, filename)
}

func DelDownloading(filename string) {
	dd := rconn.NewSet()
	dd.SRem(downloading, filename)
}

func IsDownloading(filename string) (bool, error) {
	dd := rconn.NewSet()
	return dd.SIsMember(downloading, filename)
}

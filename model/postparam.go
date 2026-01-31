package model

type Postparam struct {
	ID            int64         `json:"id" db:"id,default"`
	Duration      int           `json:"duration"  db:"duration"`
	WebpCount     int           `json:"webp_count"  db:"webp_count"`
	PlayUrl       string        `json:"play_url"  db:"play_url"`
	DownloadUrl   string        `json:"download_url"  db:"download_url"`
	ThumbLongview string        `json:"thumb_longview"  db:"thumb_longview"`
	Thumbnail     string        `json:"thumbnail"  db:"thumbnail"`
	ThumbVer      string        `json:"thumb_ver"  db:"thumb_ver"`
	ThumbHor      string        `json:"thumb_hor"  db:"thumb_hor"`
	Cover         string        `json:"cover"  db:"cover"`
	Webp          string        `json:"webp"  db:"webp"`
	Preview       string        `json:"preview"  db:"preview"`
	ThumbSeries   []interface{} `json:"thumb_series"  db:"thumb_series"`
	PartVideo     string        `json:"part_video"  db:"part_video"`
}

// 插入数据
func (p *Postparam) Insert() (err error) {

	result := DB.InsertInterfaceWithID(p, `insert into postparam($key) values($value)`)
	if result.Err != nil {
		return result.Err
	}
	p.ID = result.LastInsertId
	return
}

func (p *Postparam) Delete() (err error) {
	result := DB.Delete(`delete from  postparam where id=?`, p.ID)
	return result.Err

}

func (p *Postparam) Update() error {
	// thumb_series, err := json.Marshal(p.ThumbSeries)
	// if err != nil {
	// 	thumb_series = make([]byte, 0)
	// }
	// _, err = DB.UpdateIn(`update postparam set duration=?,webp_count=?,play_url=?,
	// 	download_url=?,thumb_longview=?,thumbnail=?, thumb_ver=?, thumb_hor=?,
	// 	cover=?,webp=?,preview=?, thumb_series=? where id=?`,
	// 	p.Duration, p.WebpCount, p.PlayUrl, p.DownloadUrl, p.ThumbLongview,
	// 	p.Thumbnail, p.ThumbVer, p.ThumbHor, p.Cover, p.Webp, p.Preview, thumb_series, p.ID,
	// )
	result := DB.UpdateInterface(p, `update postparam set  $set where id=?`, p.ID)
	return result.Err
}

func (p *Postparam) GetOne(id interface{}) (err error) {
	result := DB.Select(&p, `select * from postparam where id=?`, id)
	return result.Err
}

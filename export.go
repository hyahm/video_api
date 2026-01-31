package main

// import (
// 	"api/model"
// 	"database/sql"
// 	"os"
// 	"strconv"
// 	"strings"
// 	"time"

// 	"github.com/hyahm/goconfig"
// 	"github.com/hyahm/golog"
// )

// type OldVideo struct {
// 	ID            int64   `json:"id"`
// 	Identifier    string  `json:"identifier"`
// 	Title         string  `json:"title"`
// 	Cat           int64   `json:"cat"`
// 	Subcat        []int64 `json:"subcat"`
// 	UserId        int64   `json:"user_id"`
// 	AddTime       string  `json:"add_time"`
// 	Filename      string  `json:"file_name"`
// 	RuleId        int64   `json:"rule"`
// 	IsForce       bool    `json:"is_force"`
// 	UpdateTime    string  `json:"update_time"`
// 	ScriptStatus  int     `json:"script_status"`
// 	ScriptErr     string  `json:"script_err"`
// 	PlayUrl       string  `json:"play_url"`
// 	DownloadUrl   string  `json:"download_url"`
// 	ThumbLongview string  `json:"thumb_longview"`
// 	Thumbnail     string  `json:"thumbnail"`
// 	ThumbVer      string  `json:"thumb_ver"`
// 	ThumbHor      string  `json:"thumb_hor"`
// 	Duration      int     `json:"duration"`
// 	ThumbSeries   []int   `json:"thumb_series"`
// 	Cover         string  `json:"cover"`
// 	Performer     string  `json:"performer"`
// 	File_type     int     `json:"file_type"`
// 	Webp_count    int     `json:"webp_count"`
// 	Webp          string  `json:"webp"`
// 	Name          string  `json:"name"`
// 	Status        int     `json:"status"`
// 	Comefrom      int     `json:"comefrom"`
// 	Preview       string  `json:"preview"`
// 	Uploader      string  `json:"uploader"`
// 	Isupload      bool    `json:"isupload"`
// }

// func DateToInt64(date string) int64 {
// 	var update int64 = 0
// 	updatetime, err := time.Parse("2006-01-02 15:04:05", date)
// 	if err == nil {
// 		update = updatetime.Unix()
// 	}
// 	return update
// }

// func main() {
// 	// 导入导出video 表数据
// 	var err error
// 	startId := 179632
// 	// startId := 181530
// 	if len(os.Args) > 1 {
// 		startId, err = strconv.Atoi(os.Args[1])
// 		if err != nil {
// 			panic(err)
// 		}

// 	}
// 	golog.Info("startId: ", startId)

// 	golog.Level = golog.DEBUG
// 	// 初始化配置文件
// 	err = goconfig.InitConf("kaisa.ini", goconfig.INI)
// 	if err != nil {
// 		golog.Fatal(err)
// 	}
// 	// golog.InitLogger("log/export.log", 0, false)
// 	var subcat string
// 	// 初始化mysql
// 	model.InitMysql()
// 	for {
// 		rows, err := model.DB.GetRows(`select id,ifnull(identifier, ''),ifnull(title, ''),cat,
// 		subcat,user_id,add_time,file_name,rule,is_force,update_time,script_status,
// 		script_err,play_url,download_url,thumb_longview,thumbnail,thumb_ver,thumb_hor,
// 		ifnull(duration, 0),ifnull(thumb_series, ''),ifnull(cover, ''),ifnull(performer, ''),file_type,webp_count,webp,name,status,
// 		ifnull(comefrom, 0),preview,ifnull(uploader, '')
// 		from audios where id>=? and id<? order by id asc`, startId, startId+10)
// 		if err != nil {
// 			golog.Fatal(err)
// 		}
// 		for rows.Next() {
// 			oldvideo := OldVideo{
// 				Subcat:      make([]int64, 0),
// 				ThumbSeries: make([]int, 0),
// 			}
// 			var thumb_series string
// 			err = rows.Scan(&oldvideo.ID, &oldvideo.Identifier, &oldvideo.Title, &oldvideo.Cat,
// 				&subcat, &oldvideo.UserId, &oldvideo.AddTime, &oldvideo.Filename,
// 				&oldvideo.RuleId, &oldvideo.IsForce,
// 				&oldvideo.UpdateTime, &oldvideo.ScriptStatus, &oldvideo.ScriptErr, &oldvideo.PlayUrl,
// 				&oldvideo.DownloadUrl, &oldvideo.ThumbLongview, &oldvideo.Thumbnail, &oldvideo.ThumbVer,
// 				&oldvideo.ThumbHor, &oldvideo.Duration, &thumb_series, &oldvideo.Cover,
// 				&oldvideo.Performer, &oldvideo.File_type, &oldvideo.Webp_count, &oldvideo.Webp,
// 				&oldvideo.Name, &oldvideo.Status, &oldvideo.Comefrom, &oldvideo.Preview,
// 				&oldvideo.Uploader,
// 			)
// 			if err != nil {
// 				golog.Fatal(err)
// 			}
// 			ss := strings.Split(subcat, ",")
// 			for _, v := range ss {
// 				i64, err := strconv.ParseInt(v, 10, 64)
// 				if err != nil {
// 					continue
// 				}
// 				oldvideo.Subcat = append(oldvideo.Subcat, i64)
// 			}
// 			if err != nil {
// 				golog.Fatal(err)
// 			}
// 			// b := make([]int, 0)
// 			start := strings.Index(thumb_series, "{")
// 			end := strings.Index(thumb_series, "}")
// 			if start > 0 && end > 0 {
// 				new := thumb_series[start+1 : end]
// 				mmmm := strings.Split(new, `";`)
// 				for _, v := range mmmm {
// 					if v == "" {
// 						continue
// 					}
// 					i, err := strconv.Atoi(strings.Split(v, `:"`)[1])
// 					if err != nil {
// 						golog.Error(err)
// 						continue
// 					}
// 					oldvideo.ThumbSeries = append(oldvideo.ThumbSeries, i)
// 				}
// 			}
// 			video := &model.Video{
// 				RuleId:         oldvideo.RuleId,
// 				Identifier:     oldvideo.Identifier,
// 				ID:             oldvideo.ID,
// 				Title:          oldvideo.Title,
// 				Filename:       oldvideo.Filename,
// 				Name:           oldvideo.Name,
// 				Actor:          oldvideo.Performer,
// 				Uploader:       oldvideo.Uploader,
// 				CategoryId:     oldvideo.Cat,
// 				Comefrom:       oldvideo.Comefrom,
// 				SubcategoryIds: oldvideo.Subcat,
// 				UID:            oldvideo.UserId,
// 				CreateTime:     DateToInt64(oldvideo.AddTime),
// 				UpdateTime:     DateToInt64(oldvideo.UpdateTime),
// 				OverWrite:      oldvideo.IsForce,
// 				Pool:           false,
// 				IsUpload:       oldvideo.Isupload,
// 				Msg:            oldvideo.ScriptErr,
// 			}
// 			if oldvideo.ScriptStatus == 2 {
// 				video.Status = 2
// 			}
// 			if oldvideo.ScriptStatus == 0 {
// 				video.Status = 5
// 			}
// 			if oldvideo.ScriptStatus == 1 || oldvideo.Status == 1 {
// 				video.Status = 1
// 			}
// 			if oldvideo.Status == 3 {
// 				video.Status = 3
// 			}
// 			if oldvideo.Status == 2 {
// 				video.Status = 4
// 			}
// 			postparam := &model.Postparam{
// 				Duration:      oldvideo.Duration,
// 				WebpCount:     oldvideo.Webp_count,
// 				PlayUrl:       oldvideo.PlayUrl,
// 				DownloadUrl:   oldvideo.DownloadUrl,
// 				ThumbLongview: oldvideo.ThumbLongview,
// 				Thumbnail:     oldvideo.Thumbnail,
// 				ThumbVer:      oldvideo.ThumbVer,
// 				ThumbHor:      oldvideo.ThumbHor,
// 				Cover:         oldvideo.Cover,
// 				Webp:          oldvideo.Webp,
// 				Preview:       oldvideo.Preview,
// 				ThumbSeries:   oldvideo.ThumbSeries,
// 			}
// 			// 先查看有没有这个 video
// 			var id int64
// 			err = model.DB.GetOne("select id from video where id=?", video.ID).Scan(&id)
// 			if err != nil {
// 				if err != sql.ErrNoRows {
// 					golog.Fatal(err)
// 				}
// 				// 不存在就创建
// 				// 增加
// 				err := postparam.Insert()
// 				if err != nil {
// 					golog.Error(err)
// 					golog.Fatal(err)
// 				}
// 				golog.Info(video.Title)
// 				golog.Info(video.Identifier)
// 				video.PostId = postparam.ID
// 				err = video.Insert()
// 				if err != nil {
// 					golog.Error(err)

// 				}
// 				golog.Error(err)
// 				continue
// 			}
// 			// 存在就修改， 先看
// 			// 就查看有没有postid
// 			err = video.GetPostId()
// 			if err != nil {
// 				golog.Info(err)
// 				continue
// 			}
// 			golog.Info("this id is: ", oldvideo.ID)
// 			if video.PostId > 0 {
// 				// 修改
// 				postparam.ID = video.PostId
// 				err = postparam.Update()
// 				if err != nil {
// 					golog.Error(err)
// 					golog.Fatal(err)
// 				}
// 			} else {
// 				// 增加
// 				err := postparam.Insert()
// 				if err != nil {
// 					golog.Error(err)
// 					golog.Fatal(err)
// 				}
// 				video.PostId = postparam.ID
// 				err = video.Update()
// 				if err != nil {
// 					golog.Error(err)
// 					continue
// 				}
// 			}
// 			golog.Info(video.ID)
// 		}
// 		rows.Close()
// 		golog.Info(startId)
// 		startId += 10
// 		if startId > 200000 {
// 			os.Exit(0)
// 		}
// 	}
// }

// func main() {
// 	var x [][12]byte
// 	fmt.Println(len(x[99]))
// 	fmt.Println(x)
// }

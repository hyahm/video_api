package model

// type Rule struct {
// 	ID             int64  `json:"id"`
// 	Title          string `json:"title"`
// 	UID            int64  `json:"user_id"`
// 	Status         int    `json:"status"`
// 	RuleType       int    `json:"rule_type"`
// 	ApiPath        string `json:"api_path"`
// 	ResolvingPower string `json:"resolving_power"`
// 	Value          []byte `json:"value"`
// }

// type Value struct {
// 	Audio_url       string `json:"audio_url"`
// 	Audio_image     string `json:"audio_image"`
// 	Image_url       string `json:"image_url"`
// 	Position        string `json:"position"`
// 	Conent          string `json:"conent"`
// 	Conent_color    string `json:"conent_color"`
// 	Font_size       string `json:"font_size"`
// 	Content_postion string `json:"content_postion"`
// 	Scroll_time     string `json:"scroll_time"`

// 	Scroll_time_two string `json:"scroll_time_two"`
// 	Border          int    `json:"border"`
// 	Shadow          string `json:"shadow"`
// 	Spacing         int    `json:"spacing"`
// 	Before_time     string `json:"before_time"`
// 	After_time      string `json:"after_time"`
// 	On              string `json:"on"`
// 	Encrypt         string `json:"encrypt"`
// 	Time            string `json:"time"`
// 	Let_title       string `json:"let_title"`
// 	Margin          string `json:"margin"`
// 	Video_ratio     string `json:"video_ratio"`
// 	Second_time     string `json:"second_time"`
// 	Intercept_time  string `json:"intercept_time"`
// 	Many_intercepts string `json:"many_intercepts"`
// 	Bitrate         int    `json:"bitrate"`
// 	Fps             int    `json:"fps"`
// }

// func add() {
// 	golog.Info("add")
// 	add1()
// }

// func add1() {
// 	golog.Info("add1")
// 	add2()
// }

// func add2() {
// 	golog.Info("add2")
// }

// func TestDefer(t *testing.T) {
// 	defer golog.Sync()
// 	defer golog.Info("end")
// 	add()
// }
// func TestA(t *testing.T) {
// 	defer golog.Sync()
// 	err := goconfig.InitConf("kaisa.ini", goconfig.INI)
// 	golog.Error(err)
// 	model.InitMysql()

// 	rows, err := model.DB.GetRows("select id,title,admin_user_id,value,status,api_path,resolving_power,rule_type from admin_user_rule")
// 	if err != nil {
// 		golog.Error(err)
// 	}

// 	for rows.Next() {
// 		rule := &Rule{}
// 		rows.Scan(
// 			&rule.ID, &rule.Title, &rule.UID, &rule.Value, &rule.Status, &rule.ApiPath,
// 			&rule.ResolvingPower, &rule.RuleType)

// 		value := &Value{}
// 		err = json.Unmarshal(rule.Value, &value)
// 		if err != nil {
// 			golog.Error(err)
// 		}
// 		base := &model.RuleData{
// 			Font: model.Font{},
// 			Webp: model.Webp{},
// 			Logo: model.Logo{},
// 			M3u8: model.M3u8{},
// 			Ad:   model.Ad{},
// 			Head: model.Head{},
// 		}

// 		base.Before, err = strconv.Atoi(value.Before_time)
// 		if err != nil {
// 			golog.Error(err)
// 		}
// 		base.After, err = strconv.Atoi(value.After_time)
// 		if err != nil {
// 			golog.Error(err)
// 		}
// 		base.M3u8.Enable = value.On == "true"
// 		base.M3u8.Encrypt = value.Encrypt == "true"
// 		base.M3u8.Fps = value.Fps
// 		base.M3u8.Bitrate = value.Bitrate
// 		base.M3u8.Interval, err = strconv.Atoi(value.Time)
// 		if err != nil {
// 			golog.Error(err)
// 		}
// 		base.Head.Enable = value.Audio_url != ""
// 		base.Head.VideoUrl = value.Audio_url

// 		base.Logo.Enable = value.Audio_image != ""
// 		base.Logo.ImageUrl = value.Audio_image
// 		logo_padding, err := strconv.Atoi(value.Margin)
// 		base.Logo.Padding = logo_padding
// 		if err != nil {
// 			golog.Error(err)
// 		}
// 		base.ApiPath = rule.ApiPath
// 		base.Resolve, err = strconv.Atoi(rule.ResolvingPower)
// 		if err != nil {
// 			golog.Error(err)
// 		}
// 		base.Logo.Scale, err = strconv.Atoi(value.Video_ratio)
// 		if err != nil {
// 			golog.Error(err)
// 		}
// 		base.Logo.Position, err = strconv.Atoi(value.Position)
// 		if err != nil {
// 			golog.Error(err)
// 		}
// 		base.Webp.Enable = true
// 		base.Webp.Interval, err = strconv.Atoi(value.Intercept_time)
// 		if err != nil {
// 			golog.Error(err)
// 		}

// 		base.Webp.Start, err = strconv.Atoi(value.Second_time)
// 		if err != nil {
// 			golog.Error(err)
// 		}

// 		base.Webp.Count, err = strconv.Atoi(value.Many_intercepts)
// 		if err != nil {
// 			golog.Error(err)
// 		}

// 		base.Ad.Enable = value.Image_url != ""
// 		base.Ad.Url = value.Image_url
// 		base.Ad.Start, err = strconv.Atoi(value.Let_title)
// 		if err != nil {
// 			golog.Error(err)
// 		}

// 		base.Font.Enable = value.Conent != ""
// 		base.Font.Text = value.Conent
// 		base.Font.Border = value.Border
// 		base.Font.Color = value.Conent_color
// 		base.Font.Interval, err = strconv.Atoi(value.Scroll_time)
// 		if err != nil {
// 			golog.Error(err)
// 		}
// 		base.Font.Position, err = strconv.Atoi(value.Content_postion)
// 		if err != nil {
// 			golog.Error(err)
// 		}
// 		base.Font.Scroll, err = strconv.Atoi(value.Scroll_time_two)
// 		if err != nil {
// 			golog.Error(err)
// 		}
// 		base.Font.Shadow = value.Shadow == "true"
// 		base.Font.Size, err = strconv.Atoi(value.Font_size)
// 		if err != nil {
// 			golog.Error(err)
// 		}
// 		golog.Info(rule.ID)
// 		base.Font.Space = value.Spacing
// 		new := &model.NewRule{}
// 		new.ID = rule.ID
// 		new.UID = rule.UID
// 		new.Disable = rule.Status != 1
// 		new.RuleType = 0
// 		new.Name = rule.Title

// 		// b, err := json.Marshal(base)
// 		// if err != nil {
// 		// 	golog.Error(err)
// 		// }
// 		// new.Value = b
// 		err = new.Insert()
// 		if err != nil {
// 			golog.Error(err)
// 		}
// 	}
// }

// func TestExportVideo(t *testing.T) {
// 	defer golog.Sync()

// 	// 导入导出video 表数据

// 	startId := 1278

// 	for {
// 		golog.Info("startId: ", startId)

// 		golog.Level = golog.DEBUG
// 		// 初始化配置文件
// 		err := goconfig.InitConf("kaisa.ini", goconfig.INI)
// 		if err != nil {
// 			panic(err)
// 		}
// 		golog.InitLogger("log/export.log", 0, false)
// 		var subcat string
// 		// 初始化mysql
// 		model.InitMysql()
// 		rows, err := model.DB.GetRows(`select id,ifnull(identifier, ''),ifnull(title, ''),cat,subcat,user_id,add_time,file_name,
// 	rule,is_force,update_time,script_status,script_err,play_url,download_url,thumb_longview,thumbnail,thumb_ver,thumb_hor,
// 	duration,thumb_series,cover,performer,file_type,webp_count,webp,name,status,comefrom,preview,uploader,isupload
// 	from audios where id>=? and id<? order by id asc
// 	`, startId, startId+10)
// 		if err != nil {
// 			golog.Info(err)
// 			panic(err)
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
// 				&oldvideo.Uploader, &oldvideo.Isupload,
// 			)
// 			if err != nil {
// 				golog.Error(err)
// 				panic(err)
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
// 				golog.Error(err)
// 				panic(err)
// 			}
// 			// b := make([]int, 0)
// 			golog.Info("this id is: ", oldvideo.ID)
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

// 			// err = json.Unmarshal([]byte(video.ThumbSeries), &b)
// 			// if err != nil {
// 			// 	golog.Error(err)
// 			// }
// 			// golog.Info(b)

// 			var add int64 = 0
// 			addtime, err := time.Parse("2006-01-02 15:04:05", oldvideo.AddTime)
// 			if err == nil {
// 				add = addtime.Unix()
// 			}
// 			var update int64 = 0
// 			updatetime, err := time.Parse("2006-01-02 15:04:05", oldvideo.UpdateTime)
// 			if err == nil {
// 				update = updatetime.Unix()
// 			}
// 			video := &model.Video{
// 				RuleId:     oldvideo.RuleId,
// 				Identifier: oldvideo.Identifier,
// 				ID:         oldvideo.ID,
// 				Title:      oldvideo.Title,
// 				Filename:   oldvideo.Filename,
// 				Name:       oldvideo.Name,
// 				Actor:      oldvideo.Performer,
// 				Uploader:   oldvideo.Uploader,
// 				Category:   oldvideo.Cat,
// 				Comefrom:   oldvideo.Comefrom,
// 				Subcate:    oldvideo.Subcat,
// 				UID:        oldvideo.UserId,
// 				CreateTime: add,
// 				UpdateTime: update,
// 				OverWrite:  oldvideo.IsForce,
// 				Pool:       false,
// 				IsUpload:   oldvideo.Isupload,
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
// 			// 就查看有没有postid
// 			err = video.GetPostId()
// 			if err != nil {
// 				golog.Info(err)
// 				continue
// 			}
// 			if video.PostId > 0 {
// 				// 修改
// 				err := video.Update()
// 				if err != nil {
// 					golog.Error(err)
// 					panic(err)
// 				}
// 				postparam.ID = video.PostId
// 				err = postparam.Update()
// 				if err != nil {
// 					golog.Error(err)
// 					panic(err)
// 				}
// 			} else {
// 				// 增加
// 				err := postparam.Insert()
// 				if err != nil {
// 					golog.Error(err)
// 					panic(err)
// 				}
// 				err = video.InsertWithID(postparam.ID)
// 				if err != nil {
// 					golog.Error(err)
// 					panic(err)
// 				}

// 			}
// 			golog.Info(video.ID)
// 		}
// 		rows.Close()
// 		startId += 10
// 		if startId > 190000 {
// 			return
// 		}
// 	}
// }

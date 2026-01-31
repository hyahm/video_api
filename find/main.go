package main

import (
	"api/model"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"strconv"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
)

// https://v3.zxw95.com/maomi/maomi/om_7fqtvsny/om_7fqtvsny.mp4
// https://v3.zxw95.com/maomi/maomi/zf_cerrkqpw/zf_cerrkqpw.mp4
// go test  -run ^TestNotPlay$ api/model -v
func main() {

	defer golog.Sync()
	if len(os.Args) <= 1 {
		panic("必须指定开始的位置")
	}
	start, err := strconv.Atoi(os.Args[1])
	if err != nil {
		panic("开始的位置必须是整数")
	}
	err = goconfig.InitConf("kaisa.ini")
	if err != nil {
		panic(err)
	}

	err = model.InitMysql()
	if err != nil {
		panic(err)
	}
	// videos := make([]model.Video, 0)
	// result := model.DB.Select(&videos, "select * from video where status=2 limit ?,200", 2493+136+950)
	// result := DB.Select(&videos, "select * from video where status=2 limit 2600,2700")
	// result := DB.Select(&videos, "select * from video where status=2 limit 2700,2800")
	// result := DB.Select(&videos, "select * from video where status=2 limit 2802,2900")
	// result := DB.Select(&videos, "select * from video where status=2 limit 2906,3000")
	// if result.Err != nil {
	// 	log.Fatal(err)
	// }
	index := 0
	rs := make([]model.Resource, 0)
	result := model.DB.Select(&rs, "select * from resource")
	if result.Err != nil {
		golog.Error(result.Err)
		golog.Fatal(err)
	}
	rows, err := model.DB.GetRows("select id,project_id,uid,resource_id,identifier from video where status=2 limit ?,10000", start)
	if err != nil {
		golog.Error(err)
		golog.Fatal(err)
	}
	for rows.Next() {
		video := model.Video{}
		err = rows.Scan(&video.ID, &video.ProjectId, &video.UID, &video.ResourceID, &video.Identifier)
		if err != nil {
			golog.Error(err)
			golog.Error(video.ID)
			golog.Fatal(err)
		}
		var dir, domain string
		_, dir, err = model.GetProjectDirById(video.ProjectId)
		if err != nil {
			golog.Error(err)
			golog.Error(video.ID)
			golog.Fatal(err)
		}

		var username string
		err = model.DB.GetOne("select username from users where id=?", video.UID).Scan(&username)
		if err != nil && err != sql.ErrNoRows {
			golog.Error(err)
			golog.Error(video.ID)
			golog.Fatal(err)
		}

		for _, r := range rs {
			if r.ID == video.ResourceID {
				domain = r.Domain
			}
		}
		url := fmt.Sprintf("%s/%s/%s/%s/%s.mp4", domain, dir, username, video.Identifier, video.Identifier)
		req, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			golog.Error(url)
			golog.Error(video.ID)
			golog.Fatal(err)
		}

		cli := http.Client{}
		response, err := cli.Do(req)
		if err != nil {
			golog.Error(url)
			golog.Error(video.ID)
			golog.Fatal(err)
		}
		defer response.Body.Close()
		if response.StatusCode == 404 {
			golog.Error(url)
			golog.Info(index)
			golog.Fatal(response.StatusCode)
		}
		index++
		golog.Info(index)
	}
}

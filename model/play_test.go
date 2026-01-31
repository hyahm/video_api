package model

import (
	"database/sql"
	"fmt"
	"net/http"
	"testing"

	"github.com/hyahm/goconfig"
	"github.com/hyahm/golog"
)

// go test  -run ^TestNotPlay$ api/model -v
func TestNotPlay(t *testing.T) {
	defer golog.Sync()
	err := goconfig.InitConf("kaisa.ini")
	if err != nil {
		panic(err)
	}

	err = InitMysql()
	if err != nil {
		panic(err)
	}
	videos := make([]Video, 0)
	result := DB.Select(&videos, "select * from video where status=2 limit ?,200", 2493+136+950)
	// result := DB.Select(&videos, "select * from video where status=2 limit 2600,2700")
	// result := DB.Select(&videos, "select * from video where status=2 limit 2700,2800")
	// result := DB.Select(&videos, "select * from video where status=2 limit 2802,2900")
	// result := DB.Select(&videos, "select * from video where status=2 limit 2906,3000")
	if result.Err != nil {
		t.Fatal(err)
	}
	index := 0
	rs := make([]Resource, 0)
	DB.Select(&rs, "select * from resource")
	for _, video := range videos {

		var dir, domain string
		_, dir, err = GetProjectDirById(video.ProjectId)
		if err != nil {
			golog.Error(err)
			golog.Error(video.ID)
			t.Fatal(err)
		}

		var username string
		err = DB.GetOne("select username from users where id=?", video.UID).Scan(&username)
		if err != nil && err != sql.ErrNoRows {
			golog.Error(err)
			golog.Error(video.ID)
			t.Fatal(err)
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
			t.Fatal(err)
		}

		cli := http.Client{}
		response, err := cli.Do(req)
		if err != nil {
			golog.Error(url)
			golog.Error(video.ID)
			t.Fatal(err)
		}
		defer response.Body.Close()
		if response.StatusCode != 200 {
			golog.Error(url)
			golog.Info(index)
			t.Fatal(response.StatusCode)
		}
		index++
		golog.Info(index)
	}

	// fmt.Println(videos)
}

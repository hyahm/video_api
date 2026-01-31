package video

import (
	"api/resp"
	"net/http"
)

type RequestSaveVideo struct {
	Identifier string            `json:"identifier"`
	User       string            `json:"user"`
	Rulename   string            `json:"rulename"`
	OverWrite  bool              `json:"overwrite"`
	Pool       bool              `json:"pool"`
	Video      *RequestVideo     `json:"video"`
	PostParam  *RequestPostParam `json:"postparam"`
}

type RequestVideo struct {
	Title       string  `json:"title"`
	Keywords    string  `json:"keywords"`
	Source      string  `json:"source"`
	Comment     string  `json:"comment"`
	Description string  `json:"description"`
	Tags        string  `json:"tags"`
	Year        int     `json:"year"`
	Director    string  `json:"director"`
	Douban      float32 `json:"douban"`
	Imdb        float32 `json:"imdb"`
	Area        string  `json:"area"`
	Num         int     `json:"num"`
	Subtitle    string  `json:"subtitle"`
	Program     string  `json:"program"`
	SubCategory string  `json:"subcategory"`
	Category    string  `json:"category"`
	Actors      string  `json:"actors"`
	Count       int     `json:"count"`
}

type RequestPostParam struct {
	Duration      int    `json:"duration"`
	PlayUrl       string `json:"play_url"`
	DownloadUrl   string `json:"download_url"`
	ThumbLongview string `json:"thumb_longview"`
	Thumbnail     string `json:"thumbnail"`
	ThumbVer      string `json:"thumb_ver"`
	ThumbHor      string `json:"thumb_hor"`
	ThumbSeries   []int  `json:"thumb_series"`
	Cover         string `json:"cover"`
	WebpCount     int    `json:"webp_count"`
	Webp          string `json:"webp"`
	Preview       string `json:"preview"`
}

// `uid` int(11) NOT NULL DEFAULT '0',
// `identifier` varchar(100) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
// `title` varchar(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
// `category_id` int(11) NOT NULL DEFAULT '0',
// `subcategory_ids` json NOT NULL,
// `filename` varchar(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
// `rule_id` int(11) NOT NULL DEFAULT '0',
// `count` int(11) NOT NULL DEFAULT '0',
// `create_time` int(11) NOT NULL DEFAULT '0',
// `update_time` int(11) NOT NULL DEFAULT '0',
// `performer` int(11) NOT NULL DEFAULT '0',
// `is_end` tinyint(1) NOT NULL DEFAULT '0',
// `actor_ids` json NOT NULL,
// `douban` float NOT NULL DEFAULT '0',
// `imdb` float NOT NULL DEFAULT '0',
// `keywords` varchar(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
// `source` varchar(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
// `comment` varchar(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
// `description` text COLLATE utf8mb4_unicode_ci NOT NULL,
// `year` int(11) NOT NULL DEFAULT '0',
// `tag_id` int(11) NOT NULL DEFAULT '0',

// "update video set title=?, identifier, title)"

func VideoSave(w http.ResponseWriter, r *http.Request) {
	// rsv := xmux.GetInstance(r).Data.(*RequestSaveVideo)

	// // 通过规则。用户， identifier 获取 video 信息
	// video, err := model.GetIDByIdentifierUserRule(rsv.User, rsv.Rulename, rsv.Identifier)
	// if err != nil {
	// 	golog.Error(err)
	// 	w.Write(resp.ErrorE(err))
	// 	return
	// }
	// // 填充数据d到video
	// video.CategoryId, video.SubcateIds, err = model.GetCidAndSubIdByCategoryAndSubCategory(rsv.Video.Category, rsv.Video.SubCategory)
	// if err != nil {
	// 	golog.Error(err)
	// 	w.Write(resp.ErrorE(err))
	// 	return
	// }
	// // 获取演员和导演的id
	// video.Actors = make([]int64, 0)
	// video.DirectorId, err = model.GetDirectorIdByDirector(rsv.Video.Director)
	// if err != nil {
	// 	golog.Error(err)
	// 	w.Write(resp.ErrorE(err))
	// 	return
	// }
	// for _, actor := range strings.Split(rsv.Video.Actors, ",") {
	// 	if actor == "" {
	// 		continue
	// 	}
	// 	actorid, err := model.GetActorIdByActor(actor)
	// 	if err != nil {
	// 		golog.Error(err)
	// 		w.Write(resp.ErrorE(err))
	// 		return
	// 	}
	// 	video.Actors = append(video.Actors, actorid)
	// }
	// // 填充剩余的值
	// video.Count = rsv.Video.Count
	// video.UpdateTime = time.Now().Unix()
	// video.Cover = rsv.PostParam.Cover
	// video.Title = rsv.Video.Title
	// video.Description = rsv.Video.Description
	// video.Comment = rsv.Video.Comment
	// video.Source = rsv.Video.Source
	// video.Keywords = rsv.Video.Keywords
	// // 更新数据到video
	// err = video.Update()
	// if err != nil {
	// 	golog.Error(err)
	// 	w.Write(resp.ErrorE(err))
	// 	return
	// }
	// // 填充数据到 episode
	// episode, err := model.GetEpisodeByVideoIdNumProgram(video.ID, rsv.Video.Num, rsv.Video.Program, rsv.OverWrite)
	// if err != nil {
	// 	golog.Error(err)
	// 	w.Write(resp.ErrorE(err))
	// 	return
	// }
	// episode.UpdateTime = time.Now().Unix()
	// episode.Name = rsv.Video.Subtitle
	// episode.PlayUrl = rsv.PostParam.PlayUrl
	// episode.DownloadUrl = rsv.PostParam.DownloadUrl
	// episode.ThumbLongview = rsv.PostParam.ThumbLongview
	// episode.Thumbnail = rsv.PostParam.Thumbnail
	// episode.ThumbVer = rsv.PostParam.ThumbVer
	// episode.ThumbHor = rsv.PostParam.ThumbHor
	// episode.Duration = rsv.PostParam.Duration
	// episode.ThumbSeries = rsv.PostParam.ThumbSeries

	// episode.Webp_count = rsv.PostParam.WebpCount
	// episode.Webp = rsv.PostParam.Webp
	// episode.Preview = rsv.PostParam.Preview
	// episode.ID = video.ID
	// err = episode.Update()

	// if err != nil {
	// 	golog.Error(err)
	// 	w.Write(resp.ErrorE(err))
	// 	return
	// }
	// if rs.Identifier == "" {
	// 	w.Write(resp.Error("identifier is empty"))
	// 	return
	// }
	// if rs.UserName == "" {
	// 	w.Write(resp.Error("user is empty"))
	// 	return
	// }
	// err := rs.Update()
	// if err != nil {
	// 	golog.Error(err)
	w.Write(resp.Error("err"))
	// 	return
	// }
	// w.Write(resp.Sucess())
}

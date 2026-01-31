package api

import (
	"api/model"
	"api/resp"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
	"github.com/jlaffaye/ftp"
)

type RequestDownloadM3u8 struct {
	Title      string `json:"title"`
	Comefrom   int    `json:"comefrom"`
	Identifier string `json:"identifier"`
	M3u8Url    string `json:"m3u8_url"`
	Cat        string `json:"cat"`
	Subcat     string `json:"subcat"`
	Actor      string `json:"actor"`
	Filename   string `json:"filename"`
	FtpUserId  int64  `json:"ftp_user_id"`
	RuleName   string `json:"rulename"`
}

func DownloadM3u8(w http.ResponseWriter, r *http.Request) {
	uid := xmux.GetInstance(r).Get("uid").(int64)
	rdm := xmux.GetInstance(r).Data.(*RequestDownloadM3u8)
	//  验证 分类是不是数据这个uid的，
	err := model.ExsitsByCategoryAndSubCategory(rdm.Cat, rdm.Subcat, uid)
	if err != nil {
		golog.Error(err)
		w.Write(resp.Error("对应分类或子分类找不到"))
		return
	}
	// 判断项目是不是这个ftpid的
	ftpUser, err := model.GetFtpIdByFtpUserIdAndUserI(rdm.FtpUserId, uid)

	if err != nil {
		golog.Error(err)
		w.Write(resp.Error("ftp_user_id填写错误"))
		return
	}
	ftp_server := model.FtpServer{}

	err = ftp_server.GetFtpById(ftpUser.FtpId)

	if err != nil {
		golog.Error(err)
		w.Write(resp.Error("网络问题"))
		return
	}

	_, t, err := model.GetRuleByRuleName(rdm.RuleName, uid)
	if err != nil || t != 0 {
		golog.Error(err)
		w.Write(resp.Error("规则填写错误"))
		return
	}
	// 判断 url 是不是正常的
	uri, err := url.Parse(rdm.M3u8Url)
	if err != nil {
		w.Write(resp.ErrorE(err))
		return
	}
	fmt.Println(uri.Host)
	response, err := http.Get(rdm.M3u8Url)
	if err != nil || response.StatusCode != 200 {
		w.Write(resp.Error("m3u8地址无法访问"))
		return
	}
	// 下载视频， 发送到 ftp
	if rdm.Identifier == "" {
		rdm.Identifier = fmt.Sprintf("%d", time.Now().UnixNano())
	}
	go func() {
		var cmd *exec.Cmd
		command := fmt.Sprintf(`ffmpeg -v error -i "%s" %s.mp4`, rdm.M3u8Url, rdm.Identifier)
		if runtime.GOOS == "windows" {
			cmd = exec.Command("powershell", "/C", command)
		} else {
			cmd = exec.Command("/bin/bash", "-c", command)
		}
		err = cmd.Start()
		if err != nil {
			golog.Error("rdm.Identifier: " + rdm.Identifier + err.Error())
			w.Write(resp.ErrorE(err))
			return
		}
		err = cmd.Wait()
		if err != nil {
			golog.Error("rdm.Identifier: " + rdm.Identifier + err.Error())
			w.Write(resp.ErrorE(err))
			return
		}
		defer os.RemoveAll(rdm.Identifier + ".mp4")
		serverIp := ftp_server.Ip
		if !strings.Contains(serverIp, ":") {
			serverIp = serverIp + ":21"
		}
		c, err := ftp.Dial(serverIp, ftp.DialWithTimeout(5*time.Second))
		if err != nil {
			golog.Error("rdm.Identifier: " + rdm.Identifier + err.Error())
			return
		}

		err = c.Login(ftpUser.UserName, ftpUser.Password)
		if err != nil {
			golog.Error("rdm.Identifier: " + rdm.Identifier + err.Error())
			return
		}
		f, err := os.Open(rdm.Identifier + ".mp4")
		if err != nil {
			golog.Error("rdm.Identifier: " + rdm.Identifier + err.Error())
			return
		}

		defer f.Close()
		err = c.Stor(rdm.Identifier+".mp4", f)
		if err != nil {
			golog.Error("rdm.Identifier: " + rdm.Identifier + err.Error())
			return
		}
		// Do something with the FTP conn
		j := fmt.Sprintf(`
		{
			"identifier": "%s",
			"comefrom": %d,
			"rule": "%s",
			"filename": "%s.mp4",
			"video": {
				"cat": "%s",
				"title": "%s",
				"subcat": "%s",
				"actor": "",
				"uploader": ""
			}
		}
		`, rdm.Identifier, rdm.Comefrom, rdm.RuleName, rdm.Identifier, rdm.Cat, rdm.Title, rdm.Subcat)

		err = c.Stor(rdm.Identifier+".json", strings.NewReader(j))
		if err != nil {
			golog.Error("rdm.Identifier: " + rdm.Identifier + err.Error())
			return
		}

		if err := c.Quit(); err != nil {
			golog.Error("rdm.Identifier: " + rdm.Identifier + err.Error())
			return
		}
		golog.Info("rdm.Identifier: " + rdm.Identifier + "seccess")
	}()

	// posturl := model.GetPostUrlById(id)
	// if posturl == "" {
	// 	w.Write(resp.Error("not found posturl"))
	// 	return
	// }
	w.Write(resp.Sucess())
}

func Callback(w http.ResponseWriter, r *http.Request) {
	b, err := io.ReadAll(r.Body)
	if err != nil {
		return
	}
	golog.Info(string(b))
	w.Write(resp.Sucess())
}

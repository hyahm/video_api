package video

import (
	"api/model"
	"api/resp"
	"bytes"
	"encoding/json"
	"io"
	"net/http"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func audioSeccess(upload model.Upload) ([]byte, error) {
	return request(upload.PlayDomain+"/audit/seccess", upload)
}

func audioFail(upload model.Upload) ([]byte, error) {
	return request(upload.PlayDomain+"/audit/fail", upload)
}

func request(url string, upload model.Upload) ([]byte, error) {

	b, err := json.Marshal(upload)
	if err != nil {
		golog.Error(err)
		return nil, err
	}
	cli := http.Client{}
	golog.Info(url)
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		golog.Error(err)
		return nil, err
	}
	r, err := cli.Do(req)
	if err != nil {
		golog.Error(err)
		return nil, err
	}
	defer r.Body.Close()
	resp, err := io.ReadAll(r.Body)
	golog.Info(string(resp))
	return resp, err
}

func UploadAudit(w http.ResponseWriter, r *http.Request) {
	//
	ra := xmux.GetInstance(r).Data.(*RequestAudit)
	// status 0 失败， 1 成功
	// uid := xmux.GetInstance(r).Get("uid").(int64)
	upload := &model.Upload{}
	err := upload.GetUploadById(ra.ID)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	if upload.VideoUrl == "" {
		golog.Error("not found video file")
		w.Write(resp.Error("not found video file"))
		return
	}
	rule, err := model.GetRuleById(upload.Rule)
	if err != nil {
		golog.Error(err)
		rule.Name = ""
	}
	upload.RuleName = rule.Name
	switch ra.Status {
	case 0:
		res, err := audioFail(*upload)
		// 审核失败
		// golog.Info("审核失败: ", upload.Identifier)
		// err = upload.AuditFailed()
		// audit("审核失败", ra.Status, upload)
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}
		w.Write(res)
		return
		// // 最后都会删除原始文件
		// if upload.ImageUrl != "" {
		// 	os.RemoveAll(filepath.Join(goconfig.ReadString("store.upload"), upload.ImageUrl))
		// }
		// os.RemoveAll(filepath.Join(goconfig.ReadString("store.upload"), upload.VideoUrl))
		// 更新状态就可以了
	case 1:
		// 审核成功
		// 如果审核成功， 那么将文件拷贝到对应的ftp用户中， 将数据插入到video中 并删除 upload表的数据
		// 2个支持分布式的设计， 一个是 ftp 判断， 一个是 文件服务器，
		// 目前文件服务器是本地    ftp 也是固定地址

		res, err := audioSeccess(*upload)
		// 审核失败
		// golog.Info("审核失败: ", upload.Identifier)
		// err = upload.AuditFailed()
		if err != nil {
			golog.Error(err)
			w.Write(resp.ErrorE(err))
			return
		}

		// 通知接口第三方失败
		// audit("审核成功", ra.Status, upload)

		w.Write(res)
		return
	default:
		w.Write(resp.Error("参数错误"))
		return
	}

	// w.Write(resp.Sucess())
}

// type PostRequest struct {
// 	Identifier string `json:"identifier"`
// 	Rule       string `json:"rule"`
// 	Status     int    `json:"status"`
// 	Msg        string `json:"msg"`
// }

// func audit(msg string, status int, upload *model.Upload) {
// 	postUrl := model.GetPostUrlById(upload.UserId)
// 	if postUrl != "" {

// 		pr := PostRequest{
// 			Identifier: upload.Identifier,
// 			Msg:        msg,
// 			Rule:       upload.RuleName,
// 			Status:     status,
// 		}
// 		b, err := json.Marshal(pr)
// 		if err != nil {
// 			golog.Error(err)
// 		}
// 		golog.Info(postUrl)
// 		resp, err := http.Post(postUrl, "application/json", bytes.NewReader(b))
// 		if err != nil {
// 			golog.Error(err)
// 			return
// 		}
// 		defer resp.Body.Close()
// 		rb, err := io.ReadAll(resp.Body)
// 		if err != nil {
// 			golog.Error(err)
// 			return
// 		}
// 		golog.Info(string(rb))
// 	}
// }

// func command(shell string) error {
// 	cmd := exec.Command("/bin/bash", "-c", shell)
// 	cmderr, _ := cmd.StderrPipe()
// 	go func() {
// 		br := bufio.NewReader(cmderr)
// 		for {
// 			line, _, err := br.ReadLine()
// 			if err != nil {
// 				if err != io.EOF {
// 					golog.Error(err)
// 				}
// 				break
// 			}
// 			golog.Error(string(line))
// 		}
// 	}()

// 	a, err := cmd.Output()
// 	if err != nil {
// 		golog.Error(string(a))
// 		return err
// 	}
// 	return nil
// }

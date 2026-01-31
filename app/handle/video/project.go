package video

import (
	"api/model"
	"net/http"

	"github.com/hyahm/xmux"
)

func GetMyProject(w http.ResponseWriter, r *http.Request) {
	uid := xmux.GetInstance(r).Get("uid").(int64)

	model.GetAllProjectMap(uid)

	// username, err := model.GetUsernameById(video.UID)
	// if err != nil {
	// 	golog.Error(err)
	// 	w.Write(resp.ErrorE(err))
	// 	return
	// }

	// rulename, err := model.GetRuleNameByID(video.RuleId)
	// if err != nil {
	// 	golog.Error(err)
	// 	w.Write(resp.ErrorE(err))
	// 	return
	// }
	// var subcategory string
	// if len(video.SubcategoryIds) > 0 {
	// 	subcategory, err = model.GetSubCategoryNames(video.SubcategoryIds)
	// 	if err != nil {
	// 		golog.Error(err)
	// 		w.Write(resp.ErrorE(err))
	// 		return
	// 	}
	// }
	// categoryname, categoryenglish, err := model.GetCategoryNameAndEnglishById(video.CategoryId)
	// if err != nil {
	// 	golog.Error(err)
	// 	w.Write(resp.ErrorE(err))
	// 	return
	// }
	// // 查看是否在处理

	// p := &pkg.PoolStruct{
	// 	Category:   categoryenglish,
	// 	Identifier: video.Identifier,
	// 	Name:       video.Name,
	// 	User:       username,
	// 	Rule:       rulename,
	// 	Comefrom:   video.Comefrom,
	// 	Filename:   video.Filename,
	// 	Video: model.Title{
	// 		Title:    video.Title,
	// 		Cat:      categoryname,
	// 		Subcat:   subcategory,
	// 		Actor:    video.Actor,
	// 		Uploader: video.Uploader,
	// 	},
	// 	OverWrite: video.OverWrite,
	// 	UploadUid: video.UploadUID,
	// 	IsUpload:  video.IsUpload,
	// }
	// // 插入到 pool 中
	// send, err := json.Marshal(p)
	// if err != nil {
	// 	golog.Error(err)
	// }
	// w.Header().Add("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, p.Identifier+".json"))
	// w.Header().Add("Content-Type", "text/plain")
	// w.Write(send)
}

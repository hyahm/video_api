package api

import (
	"api/model"
	"api/resp"
	"net/http"
)

// 获取当前的资源服务器配置
func GetResource(w http.ResponseWriter, r *http.Request) {
	resource, err := model.GetDefaltResource()
	if err != nil {
		w.Write(resp.ErrorE(err))
		return
	}
	res := resp.Response{
		Data: resource,
	}
	w.Write(res.Marshal())
}

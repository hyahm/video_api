package handle

import (
	"api/model"
	"api/resp"
	"net/http"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func GetResourceDefault(w http.ResponseWriter, r *http.Request) {
	rr := &resp.Response{}
	ResourceId, err := model.GetDefaultResourceID()
	if err != nil {
		golog.Error(err)
	}
	rr.Data = ResourceId
	w.Write(rr.Marshal())
}

func SetResourceDefault(w http.ResponseWriter, r *http.Request) {
	resourceId := xmux.Var(r)["resource_id"]
	rr := &resp.Response{}
	err := model.SetDefaultResource(resourceId)
	if err != nil {
		golog.Error(err)
	}
	w.Write(rr.Marshal())
}

func GetResources(w http.ResponseWriter, r *http.Request) {
	rr := &resp.Response{}
	Resources, err := model.GetResources()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	rr.Data = Resources
	w.Write(rr.Marshal())
}

func GetResourceMap(w http.ResponseWriter, r *http.Request) {
	rr := &resp.Response{}
	Resources, err := model.GetResourceMap()
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	rr.Data = Resources
	w.Write(rr.Marshal())
}
func CreateResource(w http.ResponseWriter, r *http.Request) {
	resource := xmux.GetInstance(r).Data.(*model.Resource)
	var err error
	rr := &resp.Response{}
	if resource.ID > 0 {
		err = resource.Update()
	} else {
		err = resource.Insert()
	}
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	rr.Data = resource.ID
	w.Write(rr.Marshal())
}

func DeleteResource(w http.ResponseWriter, r *http.Request) {
	id := xmux.Var(r)["id"]
	rr := &resp.Response{}
	err := model.DeleteResource(id)
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	w.Write(rr.Marshal())
}
